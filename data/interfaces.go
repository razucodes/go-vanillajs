package data

import (
	"github.com/go-webauthn/webauthn/webauthn"
	"razucodes.com/movieshub/models"
)

type MovieStorage interface {
	GetTopMovies() ([]models.Movie, error)
	GetRandomMovies() ([]models.Movie, error)
	GetMovieByID(id int) (models.Movie, error)
	SearchMoviesByName(name string, order string, genre *int) ([]models.Movie, error)
	GetAllGenres() ([]models.Genre, error)
}

type AccountStorage interface {
	Authenticate(email string, password string) (bool, error)
	Register(name string, email string, password string) (bool, error)
	GetAccountDetails(email string) (models.User, error)
	SaveCollection(user models.User, movieID int, collection string) (bool, error)
}

type PasskeyStore interface {
	GetUserByEmail(email string) (*models.PasskeyUser, error)
	GetUserByID(id int) (*models.PasskeyUser, error)
	SaveUser(user models.PasskeyUser)
	GenSessionID() (string, error)
	GetSession(token string) (webauthn.SessionData, bool)
	SaveSession(token string, data webauthn.SessionData)
	DeleteSession(token string)
}
