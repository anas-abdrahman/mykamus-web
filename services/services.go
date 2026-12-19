// Package services holds the application's services.
package services

import (
	"context"
	"sync"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/modules/dictionary"
	"app/modules/dictionary/ogimage"
	"app/modules/integrations/claude"
	"app/modules/integrations/firebase"
	"app/modules/linguistics/arabic/babguess"
	"app/modules/linguistics/arabic/tasrifcheck"
	"app/modules/linguistics/arabic/wordforms"
)

// Services is what the application builds once and shares.
type Services struct {
	Dictionary *dictionary.Published
	// Pictures draws the share pictures; the fonts are read when first needed.
	Pictures func() (*ogimage.Drawer, error)
	Umami    Umami
	// Assistant proposes what an entry is missing, to staff only; switched off without a key.
	Assistant *claude.Assistant
	// Community opens the community API; it stays closed until the site is ready for members.
	Community bool
	// WordLists opens the word lists users share by a link. It is separate from Community: opening it
	// does not open suggestions or votes.
	WordLists bool
	// BabReviews keeps the bab suggestions of the admin's review screen until the dictionary changes.
	BabReviews *babguess.Cache
	// WordForms keeps the index that finds the verb a written form comes from.
	WordForms *wordforms.Cache
	// TasrifProblems keeps the list of entries whose verb the rules refuse for how they are written.
	TasrifProblems *tasrifcheck.Cache
	// Tasrif shows a verb's conjugation, made by the rules of package sarf, on its page. Off until a teacher has
	// checked the rules.
	Tasrif bool
	// SignIn checks Google sign-ins and tells the sign-in page which Firebase project to use.
	SignIn SignIn
	// SeedAdmin is the first admin, added by the seeders when the database has none.
	SeedAdmin SeedAdmin
}

// SeedAdmin is who the seeders add as the first admin. Without a password nobody is added.
type SeedAdmin struct {
	Name, Email, Password string
}

// SignIn is Google sign-in through Firebase. It is switched off without a project and a web key, none of which is
// secret: browsers are given them.
type SignIn struct {
	ProjectID  string
	APIKey     string
	AuthDomain string
	Verifier   *firebase.Verifier
}

// Umami is the visitor counter. It does nothing unless both fields are set.
type Umami struct {
	Script  string
	Website string
}

// New builds the services from the environment.
func New(env *config.Env, app *laravel.App) Services {
	public := app.Config().App.PublicPath()
	project := env.String("FIREBASE_PROJECT_ID", "")
	keys := firebase.KeysURL
	// Tests sign their own tokens. Anywhere else only Google's certificates are trusted.
	if env.String("APP_ENV", "production") == "testing" {
		keys = env.String("FIREBASE_KEYS_URL", keys)
	}

	return Services{
		Dictionary:     &dictionary.Published{},
		Assistant:      claude.New(env.String("ANTHROPIC_API_KEY", "")),
		Community:      env.Bool("COMMUNITY_ENABLED", false),
		WordLists:      env.Bool("WORD_LISTS_ENABLED", false),
		Tasrif:         env.Bool("TASRIF_ENABLED", false),
		BabReviews:     &babguess.Cache{},
		TasrifProblems: &tasrifcheck.Cache{},
		WordForms:      &wordforms.Cache{},
		SeedAdmin: SeedAdmin{
			Name:     env.String("SEED_ADMIN_NAME", "Admin"),
			Email:    env.String("SEED_ADMIN_EMAIL", "admin@mynasmah.com"),
			Password: env.String("SEED_ADMIN_PASSWORD", "password"),
		},
		SignIn: SignIn{
			ProjectID:  project,
			APIKey:     env.String("FIREBASE_WEB_API_KEY", ""),
			AuthDomain: env.String("FIREBASE_AUTH_DOMAIN", project+".firebaseapp.com"),
			Verifier:   &firebase.Verifier{ProjectID: project, KeysURL: keys},
		},
		Pictures: sync.OnceValues(func() (*ogimage.Drawer, error) {
			return ogimage.New(public)
		}),
		Umami: Umami{
			Script:  env.String("UMAMI_SCRIPT_URL", ""),
			Website: env.String("UMAMI_WEBSITE_ID", ""),
		},
	}
}

// From reads the services back from a request or context.
func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
