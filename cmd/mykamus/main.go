// Command mykamus is the MyKamus web server and its few maintenance tasks.
//
//	mykamus serve         run the site (the default)
//	mykamus migrate       create or update the database, and import the dictionary into an empty one
//	mykamus admin:create  add someone who may work on the dictionary
package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/term"

	"mykamus/internal/auth"
	"mykamus/internal/config"
	"mykamus/internal/database"
	"mykamus/internal/dictionary"
	"mykamus/internal/store"
	"mykamus/internal/web"
)

func main() {
	command := "serve"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	settings, err := config.Load()
	if err == nil {
		err = run(ctx, command, settings)
	}
	if err != nil {
		slog.Error(command+" failed", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, command string, settings config.Config) error {
	pool, err := pgxpool.New(ctx, settings.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect to the database: %w", err)
	}
	defer pool.Close()

	switch command {
	case "serve":
		return serve(ctx, settings, pool)
	case "migrate":
		added, err := database.Migrate(ctx, pool, settings.DictionaryPath)
		if err == nil {
			slog.Info("database is up to date", "words_imported", added)
		}
		return err
	case "admin:create":
		return createStaff(ctx, store.New(pool))
	}
	return fmt.Errorf("unknown command %q", command)
}

func serve(ctx context.Context, settings config.Config, pool *pgxpool.Pool) error {
	published, err := dictionary.Load(ctx, store.New(pool))
	if err != nil {
		return err
	}
	server, err := web.New(settings, pool, published, ".")
	if err != nil {
		return err
	}

	listener := &http.Server{
		Addr:              settings.Address,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	failed := make(chan error, 1)
	go func() { failed <- listener.ListenAndServe() }()
	slog.Info("serving", "address", "http://"+settings.Address, "words", published.Current().Len())

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}

	closing, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := listener.Shutdown(closing); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func createStaff(ctx context.Context, queries *store.Queries) error {
	input := bufio.NewReader(os.Stdin)
	ask := func(question string) (string, error) {
		fmt.Print(question + ": ")
		answer, err := input.ReadString('\n')
		return strings.TrimSpace(answer), err
	}

	name, err := ask("Name")
	if err != nil {
		return err
	}
	email, err := ask("Email address")
	if err != nil {
		return err
	}
	admin, err := ask("Admin (no means teacher)? [Y/n]")
	if err != nil {
		return err
	}
	role := auth.Admin
	if strings.HasPrefix(strings.ToLower(admin), "n") {
		role = auth.Teacher
	}

	fmt.Printf("Password (at least %d characters): ", auth.ShortestPassword)
	var password string
	if term.IsTerminal(int(os.Stdin.Fd())) {
		hidden, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		if err != nil {
			return err
		}
		password = string(hidden)
	} else if password, err = ask(""); err != nil {
		return err
	}

	if _, err := (auth.Service{Queries: queries}).Create(ctx, name, email, password, role); err != nil {
		return err
	}
	fmt.Println("Saved.")
	return nil
}
