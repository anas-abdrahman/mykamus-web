// Package firebase checks the ID tokens that Firebase Authentication hands out after a Google sign-in. Only the
// check happens here: accounts are our own.
package firebase

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// KeysURL is where Google publishes the certificates its tokens are signed with.
const KeysURL = "https://www.googleapis.com/robot/v1/metadata/x509/securetoken@system.gserviceaccount.com"

const (
	// How long the certificates are kept before they are asked for again.
	keysLife = time.Hour
	// How far another machine's clock may be ahead of ours.
	skew = time.Minute
	// A key id we do not know makes us ask Google again only when the certificates are older than this.
	unknownKeyRetry = time.Minute
	// How long Google may take to answer, and how much of the answer is read.
	fetchTimeout    = 10 * time.Second
	mostKeysPayload = 1 << 20
)

const (
	// signingAlgorithm is how Firebase signs its tokens.
	signingAlgorithm = "RS256"
	// issuerPrefix is followed by the project id in the issuer of a token.
	issuerPrefix = "https://securetoken.google.com/"
	// googleProvider is the sign-in provider of a person who used their Google account.
	googleProvider = "google.com"
)

// ErrToken says the token does not prove a Google sign-in to this project.
var ErrToken = errors.New("the sign-in could not be verified")

// Person is who a token says signed in.
type Person struct {
	Subject string
	Name    string
	Email   string
}

// Verifier checks the tokens of one Firebase project.
type Verifier struct {
	ProjectID string
	KeysURL   string

	// mu guards keys and fetched. refresh lets one request at a time ask Google, without holding mu meanwhile, so
	// requests that find fresh certificates never wait for it.
	mu      sync.RWMutex
	refresh sync.Mutex
	keys    map[string]*rsa.PublicKey
	fetched time.Time
}

type header struct {
	Algorithm string `json:"alg"`
	KeyID     string `json:"kid"`
}

type claims struct {
	Audience      string `json:"aud"`
	Issuer        string `json:"iss"`
	Subject       string `json:"sub"`
	Expires       int64  `json:"exp"`
	IssuedAt      int64  `json:"iat"`
	Name          string `json:"name"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Firebase      struct {
		Provider string `json:"sign_in_provider"`
	} `json:"firebase"`
}

// Verify returns who signed in, when the token is signed by Google, meant for this project, still valid and the
// result of signing in with Google to a confirmed e-mail address.
func (verifier *Verifier) Verify(ctx context.Context, token string) (Person, error) {
	parts := strings.Split(token, ".")
	if verifier.ProjectID == "" || len(parts) != 3 {
		return Person{}, ErrToken
	}
	var head header
	var body claims
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || decode(parts[0], &head) != nil || decode(parts[1], &body) != nil || head.Algorithm != signingAlgorithm {
		return Person{}, ErrToken
	}

	key, err := verifier.key(ctx, head.KeyID)
	if err != nil {
		return Person{}, err
	}
	signed := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if rsa.VerifyPKCS1v15(key, crypto.SHA256, signed[:], signature) != nil {
		return Person{}, ErrToken
	}

	now := time.Now()
	switch {
	case body.Audience != verifier.ProjectID,
		body.Issuer != issuerPrefix+verifier.ProjectID,
		body.Subject == "",
		now.After(time.Unix(body.Expires, 0)),
		now.Add(skew).Before(time.Unix(body.IssuedAt, 0)),
		body.Firebase.Provider != googleProvider,
		body.Email == "" || !body.EmailVerified:
		return Person{}, ErrToken
	}
	return Person{Subject: body.Subject, Name: body.Name, Email: strings.ToLower(body.Email)}, nil
}

func decode(part string, into any) error {
	raw, err := base64.RawURLEncoding.DecodeString(part)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, into)
}

// key finds the certificate a token names, asking Google again when ours are old or do not have it.
func (verifier *Verifier) key(ctx context.Context, id string) (*rsa.PublicKey, error) {
	found, known, stale := verifier.cached(id)
	if stale {
		verifier.refresh.Lock()
		defer verifier.refresh.Unlock()
		// Whoever held the turn before may have asked Google already.
		if found, known, stale = verifier.cached(id); stale {
			keys, err := fetch(ctx, verifier.KeysURL)
			if err != nil {
				return nil, fmt.Errorf("fetch the sign-in certificates: %w", err)
			}
			verifier.mu.Lock()
			verifier.keys, verifier.fetched = keys, time.Now()
			verifier.mu.Unlock()
			found, known = keys[id], keys[id] != nil
		}
	}
	if !known {
		return nil, ErrToken
	}
	return found, nil
}

// cached is the certificate we hold for a key id, and whether Google must be asked again: our certificates are old,
// or do not have the id. A made-up key id must not make us ask Google on every request.
func (verifier *Verifier) cached(id string) (key *rsa.PublicKey, known, stale bool) {
	verifier.mu.RLock()
	defer verifier.mu.RUnlock()
	key, known = verifier.keys[id]
	age := time.Since(verifier.fetched)
	return key, known, age > keysLife || (!known && age > unknownKeyRetry)
}

func fetch(ctx context.Context, url string) (map[string]*rsa.PublicKey, error) {
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", response.StatusCode)
	}

	var certificates map[string]string
	if err := json.NewDecoder(io.LimitReader(response.Body, mostKeysPayload)).Decode(&certificates); err != nil {
		return nil, err
	}
	keys := map[string]*rsa.PublicKey{}
	for id, text := range certificates {
		block, _ := pem.Decode([]byte(text))
		if block == nil {
			continue
		}
		certificate, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, err
		}
		if key, ok := certificate.PublicKey.(*rsa.PublicKey); ok {
			keys[id] = key
		}
	}
	return keys, nil
}
