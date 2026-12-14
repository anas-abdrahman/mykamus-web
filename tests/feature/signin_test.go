package feature_test

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// google stands in for Firebase: it publishes a certificate and signs tokens with its key.
type google struct{ key *rsa.PrivateKey }

func openSignIn(t *testing.T) (*laraveltest.Client, google) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	certificate := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, certificate, certificate, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keys := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{
			"one": string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})),
		})
	}))
	t.Cleanup(keys.Close)

	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_URL": "https://kamus.test", "COMMUNITY_ENABLED": "true", "ANTHROPIC_API_KEY": "",
		"FIREBASE_PROJECT_ID": "test-project", "FIREBASE_WEB_API_KEY": "test-key", "FIREBASE_KEYS_URL": keys.URL,
	}))
	return client, google{key}
}

// token is a good Google sign-in for the address, changed as a test asks.
func (g google) token(t *testing.T, subject, email string, change map[string]any) string {
	t.Helper()
	claims := map[string]any{
		"aud": "test-project", "iss": "https://securetoken.google.com/test-project", "sub": subject,
		"iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix(),
		"name": "Nur Aisyah", "email": email, "email_verified": true,
		"firebase": map[string]any{"sign_in_provider": "google.com"},
	}
	for name, value := range change {
		claims[name] = value
	}
	part := func(value any) string {
		encoded, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		return base64.RawURLEncoding.EncodeToString(encoded)
	}
	signed := part(map[string]string{"alg": "RS256", "kid": "one"}) + "." + part(claims)
	sum := sha256.Sum256([]byte(signed))
	signature, err := rsa.SignPKCS1v15(rand.Reader, g.key, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	return signed + "." + base64.RawURLEncoding.EncodeToString(signature)
}

func accounts(t *testing.T, client *laraveltest.Client) int {
	t.Helper()
	rows, err := db.Select[struct{ Total int }](client.Context(), "SELECT count(*) AS total FROM community.identities")
	if err != nil {
		t.Fatal(err)
	}
	return rows[0].Total
}

// The first sign-in makes an account of our own; the next one finds it again. Deleting it erases the address.
func TestGoogleSignIn(t *testing.T) {
	client, google := openSignIn(t)
	browser := client.NewBrowser()
	sent := browser.PostJSON("/community/login", map[string]any{"id_token": google.token(t, "g-1", "Aisyah@example.test", nil)})
	want(t, 200, sent.Status, sent.Body)
	contains(t, browser.Get("/community").Body, "Nur Aisyah")

	people, err := db.Select[struct{ Email, Handle, Role string }](client.Context(), `SELECT u.email, p.handle, u.role
FROM community.identities i JOIN identity.users u ON u.id = i.user_id JOIN community.profiles p ON p.user_id = u.id`)
	if err != nil || len(people) != 1 {
		t.Fatalf("%v %v", people, err)
	}
	if got := people[0]; got.Email != "aisyah@example.test" || got.Handle != "nuraisyah" || got.Role != "learner" {
		t.Errorf("account %+v", got)
	}

	client.NewBrowser().PostJSON("/community/login", map[string]any{"id_token": google.token(t, "g-1", "aisyah@example.test", nil)})
	if got := accounts(t, client); got != 1 {
		t.Fatalf("%d accounts after signing in twice", got)
	}

	gone := browser.PostJSON("/community/account/delete", map[string]any{})
	want(t, 200, gone.Status, gone.Body)
	left, err := db.Select[struct{ Total int }](client.Context(),
		"SELECT count(*) AS total FROM identity.users WHERE email = 'aisyah@example.test'")
	if err != nil || left[0].Total != 0 || accounts(t, client) != 0 {
		t.Fatalf("still there: %v %v", left, err)
	}
}

func TestSignInRefusesWhatGoogleDidNotProve(t *testing.T) {
	client, google := openSignIn(t)
	good := google.token(t, "g-2", "someone@example.test", nil)
	cases := map[string]string{
		"another project":  google.token(t, "g-2", "someone@example.test", map[string]any{"aud": "other"}),
		"expired":          google.token(t, "g-2", "someone@example.test", map[string]any{"exp": time.Now().Add(-time.Minute).Unix()}),
		"unverified":       google.token(t, "g-2", "someone@example.test", map[string]any{"email_verified": false}),
		"password sign-in": google.token(t, "g-2", "someone@example.test", map[string]any{"firebase": map[string]any{"sign_in_provider": "password"}}),
		"signature":        good[:strings.LastIndex(good, ".")+1] + "c2lnbmVk",
		"nonsense":         "not-a-token",
	}
	for name, token := range cases {
		client.NewBrowser().PostJSON("/community/login", map[string]any{"id_token": token})
		if got := accounts(t, client); got != 0 {
			t.Fatalf("%s made an account", name)
		}
	}
}

// A Google account must not open a staff account, even with the same address.
func TestSignInLeavesStaffAlone(t *testing.T) {
	client, google := openSignIn(t)
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.Admin })
	browser := client.NewBrowser()
	browser.PostJSON("/community/login", map[string]any{"id_token": google.token(t, "g-3", admin.Email, nil)})
	if accounts(t, client) != 0 {
		t.Fatal("a staff account was linked")
	}
	if got := browser.Get("/admin"); got.Status == 200 && strings.Contains(got.Body, "admin/Entries") {
		t.Fatal("the admin pages opened")
	}
}

// The app gets a key of ours for the same Google sign-in.
func TestAppSignsInWithGoogle(t *testing.T) {
	client, google := openSignIn(t)
	made := client.PostJSON("/api/v1/community/google", map[string]any{"id_token": google.token(t, "g-4", "app@example.test", nil)})
	want(t, 201, made.Status, made.Body)
	if key, _ := decode(t, made.Body)["token"].(string); len(key) < 20 {
		t.Errorf("key %q", key)
	}
}
