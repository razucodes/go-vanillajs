package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"razucodes.com/movieshub/data"
	"razucodes.com/movieshub/handlers"
	"razucodes.com/movieshub/logger"
)

func initializeLogger() *logger.Logger {
	logInstance, err := logger.NewLogger("movieshub.loh")
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	return logInstance
}

func main() {
	logInstance := initializeLogger()
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Printf("No .env file found or failed to load: %v", err)
	}
	// Database Connection
	dbConnStr := os.Getenv("DATABASE_URL")
	if dbConnStr == "" {
		log.Fatalf("DATABASE_URL not set in environment")
	}
	db, err := sql.Open("postgres", dbConnStr)
	if err != nil {
		log.Fatalf("Failed to connect to the DB:%v", err)
	}
	defer db.Close()

	// Initialize Data Repository for Movies

	movieRepo, err := data.NewMovieRepository(db, logInstance)
	if err != nil {
		log.Fatalf("Failed to initialize the repository")
	}

	accountRepo, err := data.NewAccountRepository(db, logInstance)
	if err != nil {
		log.Fatalf("Failed to initialize account repository: %v", err)
	}

	// Movie API
	movieHandler := handlers.NewMovieHandler(movieRepo, logInstance)
	http.HandleFunc("/api/movies/random", movieHandler.GetRandomMovies)
	http.HandleFunc("/api/movies/top", movieHandler.GetTopMovies)
	http.HandleFunc("/api/movies/search", movieHandler.SearchMovies)
	http.HandleFunc("/api/movies/", movieHandler.GetMovie)
	http.HandleFunc("/api/genres", movieHandler.GetGenres)

	// Account API
	accountHandler := handlers.NewAccountHandler(accountRepo, logInstance)
	http.HandleFunc("POST /api/account/register/", accountHandler.Register)
	http.HandleFunc("POST /api/account/authenticate/", accountHandler.Authenticate)
	http.Handle("/api/account/favorites/",
		accountHandler.AuthMiddleware(http.HandlerFunc(accountHandler.GetFavorites)))
	http.Handle("/api/account/watchlist/",
		accountHandler.AuthMiddleware(http.HandlerFunc(accountHandler.GetWatchlist)))
	http.Handle("POST /api/account/save-to-collection/",
		accountHandler.AuthMiddleware(http.HandlerFunc(accountHandler.SaveToCollection)))

	// Passkeys (WebAuthn)
	rpOrigin := os.Getenv("WEBAUTHN_ORIGIN")
	if rpOrigin == "" {
		rpOrigin = "http://localhost:8080"
	}
	rpID := os.Getenv("WEBAUTHN_RPID")
	if rpID == "" {
		rpID = "localhost"
	}
	webAuthnManager, err := webauthn.New(&webauthn.Config{
		RPDisplayName: "MovieHub",
		RPID:          rpID,
		RPOrigins:     []string{rpOrigin},
	})
	if err != nil {
		log.Fatalf("Failed to initialize WebAuthn: %v", err)
	}
	passkeyRepo := data.NewPasskeyRepository(db, logInstance)
	webAuthnHandler := handlers.NewWebAuthnHandler(passkeyRepo, logInstance, webAuthnManager)
	http.Handle("POST /api/passkey/registration-begin",
		accountHandler.AuthMiddleware(http.HandlerFunc(webAuthnHandler.WebAuthnRegistrationBeginHandler)))
	http.Handle("POST /api/passkey/registration-end",
		accountHandler.AuthMiddleware(http.HandlerFunc(webAuthnHandler.WebAuthnRegistrationEndHandler)))
	http.HandleFunc("POST /api/passkey/authentication-begin", webAuthnHandler.WebAuthnAuthenticationBeginHandler)
	http.HandleFunc("POST /api/passkey/authentication-end", webAuthnHandler.WebAuthnAuthenticationEndHandler)

	// Client-side routes: serve index.html so a refresh doesn't give a 404
	catchAllHandler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, r, "./public/index.html")
	}
	ssrMovieHandler := handlers.SSRMovieDetailsHandler(movieRepo, logInstance)
	http.HandleFunc("/movies", catchAllHandler)
	http.HandleFunc("/movies/", func(w http.ResponseWriter, r *http.Request) {
		// /movies/{id} is rendered on the server
		if strings.Count(r.URL.Path, "/") == 2 {
			ssrMovieHandler(w, r)
		} else {
			catchAllHandler(w, r)
		}
	})
	http.HandleFunc("/account/", catchAllHandler)

	// Static files (frontend)
	// no-cache: the browser may keep files but must check for a newer version
	// each time (a cheap 304 when unchanged), so changes show up on reload
	fileServer := http.FileServer(http.Dir("public"))
	http.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		fileServer.ServeHTTP(w, r)
	}))
	fmt.Println("Serving the files")
	const addr = ":8080"
	err = http.ListenAndServe(addr, nil)
	if err != nil {
		logInstance.Error("Server failed", err)
		log.Fatalf("Server failed: %v", err)
	}

}
