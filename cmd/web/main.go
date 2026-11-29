package main

import (
	"context"
	"embed"
	"log"
	"net/http"
	"os"
	"runtime/debug"
	"time"

	"github.com/Zigelzi/go-tiimit/internal/db"
	"github.com/joho/godotenv"

	// Embeds the time zone data so Europe/Helsinki loads without the OS copy.
	_ "time/tzdata"
)

//go:embed static
var staticFiles embed.FS

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Printf("failed to load .env file: %v", err)
	}
	settings, err := readServerSettings(os.Getenv)
	if err != nil {
		log.Fatalf("reading the server settings failed: %v", err)
	}
	version := buildVersion(debug.ReadBuildInfo())
	log.Printf("Tiumo version %s, environment %s", version, settings.env)

	newDb, err := db.InitDB(os.Getenv("DB_PATH"))
	if err != nil {
		log.Fatalf("initializing database from DB_PATH failed: %v", err)
		return
	}
	defer newDb.Close()

	err = db.RunMigrations(newDb)
	if err != nil {
		log.Fatalf("failed to run migrations: %v", err)
		return
	}

	postHogApiKey := os.Getenv("POSTHOG_API_KEY")
	if postHogApiKey == "" {
		log.Printf("POSTHOG_API_KEY environment variable is not set. Starting without PostHog.")
	}

	cfg := webConfig{
		queries:  db.New(newDb),
		db:       newDb,
		address:  settings.address,
		env:      settings.env,
		phApiKey: postHogApiKey,
		now:      time.Now,
	}

	// The first user of an empty database comes from these settings; on a
	// database with users they are ignored (milestone 03).
	outcome, err := cfg.ensureFirstUser(context.Background(),
		os.Getenv(firstUserUsernameSetting), os.Getenv(firstUserPasswordSetting))
	if err != nil {
		log.Fatalf("creating the first user failed: %v", err)
	}
	switch outcome {
	case firstUserCreated:
		log.Printf("Created the first user from %s and %s", firstUserUsernameSetting, firstUserPasswordSetting)
	case firstUserNotSet:
		log.Printf("The database has no users: nobody can log in until %s and %s are set", firstUserUsernameSetting, firstUserPasswordSetting)
	}

	server := http.Server{
		Handler: cfg.routes(),
		Addr:    cfg.address,
	}
	log.Printf("Starting server on address %s", cfg.address)
	log.Fatal(server.ListenAndServe())
}

// routes returns the app's handler: every route, wrapped in the middleware
// that puts the logged-in user and the PostHog key on the request.
func (cfg *webConfig) routes() http.Handler {
	mux := http.NewServeMux()

	// staticFiles holds the files under static/, so /static/x serves static/x.
	mux.Handle("/static/", disableCacheInDevMode(http.FileServerFS(staticFiles), cfg.env))

	mux.HandleFunc("/{$}", cfg.handleIndexPage)

	// Practices
	mux.HandleFunc("GET /practices/new", handleRedirectHome)
	mux.HandleFunc("GET "+importRefusalPath, handleRedirectHome)
	mux.Handle("GET /practices/{id}", requireAuth(http.HandlerFunc(cfg.handleViewPracticePage)))
	mux.Handle("GET /practices/{practice_id}/teams/{team_number}", requireAuth(http.HandlerFunc(cfg.handleViewTeam)))
	mux.Handle("POST /practices/{practice_id}/players/{player_id}", requireAuth(http.HandlerFunc(cfg.handleMovePlayer)))
	mux.Handle("POST /practices/{practice_id}/players/{player_id}/vest", requireAuth(http.HandlerFunc(cfg.handleTogglePlayerVest)))
	mux.Handle("POST /practice", requireAuth(http.HandlerFunc(cfg.handleCreatePractice)))

	// Players
	mux.Handle("GET /players", requireAuth(http.HandlerFunc(cfg.handleViewPlayersPage)))
	mux.Handle("POST /players", requireAuth(http.HandlerFunc(cfg.handleAddPlayerToClub)))
	mux.Handle("GET /players/{id}", requireAuth(http.HandlerFunc(cfg.handleViewPlayerRow)))
	mux.Handle("POST /players/{id}", requireAuth(http.HandlerFunc(cfg.handleSavePlayerRow)))
	mux.Handle("GET /players/{id}/edit", requireAuth(http.HandlerFunc(cfg.handleEditPlayerRow)))
	mux.Handle("GET /players/add", requireAuth(http.HandlerFunc(cfg.handleAddPlayerForm)))
	mux.Handle("PUT /players/{id}/inactivate", requireAuth(http.HandlerFunc(cfg.handleSetPlayerInactive)))

	// Users
	mux.Handle("GET /users", requireAuth(http.HandlerFunc(cfg.handleViewUsersPage)))
	mux.Handle("POST /users/invites", requireAuth(http.HandlerFunc(cfg.handleCreateInvite)))

	// Invites are public: the link is how someone without an account signs up.
	mux.HandleFunc("GET /invites/{token}", cfg.handleSignUpPage)
	mux.HandleFunc("POST /invites/{token}", cfg.handleSignUp)

	// Auth
	mux.HandleFunc("GET /login", cfg.handleLoginPage)
	mux.HandleFunc("POST /login", cfg.handleLoginUser)
	mux.HandleFunc("POST /logout", cfg.handleLogout)

	return cfg.analyticsMiddleware(cfg.authMiddleware(mux))
}

func disableCacheInDevMode(next http.Handler, env string) http.Handler {
	if env != "development" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}
