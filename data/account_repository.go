package data

import (
	"database/sql"
	"errors"
	"strconv"
	"time"

	"golang.org/x/crypto/bcrypt"
	"razucodes.com/movieshub/logger"
	"razucodes.com/movieshub/models"
)

type AccountRepository struct {
	db     *sql.DB
	logger *logger.Logger
}

func NewAccountRepository(db *sql.DB, log *logger.Logger) (*AccountRepository, error) {
	return &AccountRepository{
		db:     db,
		logger: log,
	}, nil
}

func (r *AccountRepository) Register(name, email, password string) (bool, error) {
	if name == "" || email == "" || password == "" {
		r.logger.Error("Registration validation failed: missing required fields", nil)
		return false, ErrRegistrationValidation
	}

	var exists bool
	err := r.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`, email).Scan(&exists)
	if err != nil {
		r.logger.Error("Failed to check existing user", err)
		return false, err
	}
	if exists {
		r.logger.Error("User already exists with email: "+email, ErrUserAlreadyExists)
		return false, ErrUserAlreadyExists
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		r.logger.Error("Failed to hash password", err)
		return false, err
	}

	var userID int
	err = r.db.QueryRow(`
		INSERT INTO users (name, email, password_hashed, time_created)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`, name, email, string(hashedPassword), time.Now()).Scan(&userID)
	if err != nil {
		r.logger.Error("Failed to register user", err)
		return false, err
	}

	return true, nil
}

func (r *AccountRepository) Authenticate(email string, password string) (bool, error) {
	if email == "" || password == "" {
		r.logger.Error("Authentication validation failed: missing credentials", nil)
		return false, ErrAuthenticationValidation
	}

	var user models.User
	err := r.db.QueryRow(`
		SELECT id, name, email, password_hashed
		FROM users
		WHERE email = $1 AND time_deleted IS NULL
	`, email).Scan(&user.ID, &user.Name, &user.Email, &user.PasswordHashed)
	if err == sql.ErrNoRows {
		r.logger.Error("User not found for email: "+email, nil)
		return false, ErrAuthenticationValidation
	}
	if err != nil {
		r.logger.Error("Failed to query user for authentication", err)
		return false, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHashed), []byte(password)); err != nil {
		r.logger.Error("Password mismatch for email: "+email, nil)
		return false, ErrAuthenticationValidation
	}

	// Don't fail authentication just because the last-login update failed
	if _, err := r.db.Exec(`UPDATE users SET last_login = $1 WHERE id = $2`, time.Now(), user.ID); err != nil {
		r.logger.Error("Failed to update last login", err)
	}

	return true, nil
}

func (r *AccountRepository) GetAccountDetails(email string) (models.User, error) {
	var user models.User
	err := r.db.QueryRow(`
		SELECT id, name, email
		FROM users
		WHERE email = $1 AND time_deleted IS NULL
	`, email).Scan(&user.ID, &user.Name, &user.Email)
	if err == sql.ErrNoRows {
		r.logger.Error("User not found for email: "+email, nil)
		return models.User{}, ErrUserNotFound
	}
	if err != nil {
		r.logger.Error("Failed to query user by email", err)
		return models.User{}, err
	}

	if user.Favorites, err = r.getCollection(user.ID, "favorite"); err != nil {
		return user, err
	}
	if user.Watchlist, err = r.getCollection(user.ID, "watchlist"); err != nil {
		return user, err
	}
	return user, nil
}

func (r *AccountRepository) getCollection(userID int, relation string) ([]models.Movie, error) {
	rows, err := r.db.Query(`
		SELECT m.id, m.tmdb_id, m.title, m.tagline, m.release_year,
		       m.overview, m.score, m.popularity, m.language,
		       m.poster_url, m.trailer_url
		FROM movies m
		JOIN user_movies um ON m.id = um.movie_id
		WHERE um.user_id = $1 AND um.relation_type = $2
		ORDER BY um.time_added DESC
	`, userID, relation)
	if err != nil {
		r.logger.Error("Failed to query user "+relation, err)
		return nil, err
	}
	defer rows.Close()

	movies := []models.Movie{}
	for rows.Next() {
		var m models.Movie
		if err := rows.Scan(
			&m.ID, &m.TMDB_ID, &m.Title, &m.Tagline, &m.ReleaseYear,
			&m.Overview, &m.Score, &m.Popularity, &m.Language,
			&m.PosterURL, &m.TrailerURL,
		); err != nil {
			r.logger.Error("Failed to scan "+relation+" movie row", err)
			return nil, err
		}
		movies = append(movies, m)
	}
	return movies, rows.Err()
}

func (r *AccountRepository) SaveCollection(user models.User, movieID int, collection string) (bool, error) {
	if movieID <= 0 {
		r.logger.Error("SaveCollection failed: invalid movie ID", nil)
		return false, errors.New("invalid movie ID")
	}
	if collection != "favorite" && collection != "watchlist" {
		r.logger.Error("SaveCollection failed: invalid collection type", nil)
		return false, errors.New("collection must be 'favorite' or 'watchlist'")
	}

	var userID int
	err := r.db.QueryRow(`
		SELECT id FROM users WHERE email = $1 AND time_deleted IS NULL
	`, user.Email).Scan(&userID)
	if err == sql.ErrNoRows {
		r.logger.Error("User not found", nil)
		return false, ErrUserNotFound
	}
	if err != nil {
		r.logger.Error("Failed to query user ID", err)
		return false, err
	}

	// ON CONFLICT: the movie is already in the collection, which counts as success
	_, err = r.db.Exec(`
		INSERT INTO user_movies (user_id, movie_id, relation_type, time_added)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, movie_id, relation_type) DO NOTHING
	`, userID, movieID, collection, time.Now())
	if err != nil {
		r.logger.Error("Failed to save movie to "+collection, err)
		return false, err
	}

	r.logger.Info("Saved movie " + strconv.Itoa(movieID) + " to " + collection)
	return true, nil
}

var (
	ErrRegistrationValidation   = errors.New("registration failed")
	ErrAuthenticationValidation = errors.New("authentication failed")
	ErrUserAlreadyExists        = errors.New("user already exists")
	ErrUserNotFound             = errors.New("user not found")
)
