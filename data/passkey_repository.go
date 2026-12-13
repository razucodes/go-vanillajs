package data

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"sync"

	"github.com/go-webauthn/webauthn/webauthn"
	"razucodes.com/movieshub/logger"
	"razucodes.com/movieshub/models"
)

// PasskeyRepository stores WebAuthn credentials in the database and the
// short-lived WebAuthn ceremony sessions in memory.
type PasskeyRepository struct {
	db       *sql.DB
	mu       sync.Mutex
	sessions map[string]webauthn.SessionData
	log      *logger.Logger
}

func NewPasskeyRepository(db *sql.DB, log *logger.Logger) *PasskeyRepository {
	return &PasskeyRepository{
		db:       db,
		sessions: make(map[string]webauthn.SessionData),
		log:      log,
	}
}

func (r *PasskeyRepository) GenSessionID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

func (r *PasskeyRepository) GetSession(token string) (webauthn.SessionData, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	val, ok := r.sessions[token]
	return val, ok
}

func (r *PasskeyRepository) SaveSession(token string, data webauthn.SessionData) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sessions[token] = data
}

func (r *PasskeyRepository) DeleteSession(token string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.sessions, token)
}

func (r *PasskeyRepository) GetUserByEmail(email string) (*models.PasskeyUser, error) {
	var userID int
	err := r.db.QueryRow("SELECT id FROM users WHERE email = $1 AND time_deleted IS NULL", email).Scan(&userID)
	if err != nil {
		r.log.Error("Failed to find user "+email, err)
		return nil, err
	}
	return r.loadUser(userID, email)
}

func (r *PasskeyRepository) GetUserByID(id int) (*models.PasskeyUser, error) {
	var email string
	err := r.db.QueryRow("SELECT email FROM users WHERE id = $1 AND time_deleted IS NULL", id).Scan(&email)
	if err != nil {
		r.log.Error("Failed to find user "+strconv.Itoa(id), err)
		return nil, err
	}
	return r.loadUser(id, email)
}

func (r *PasskeyRepository) loadUser(userID int, email string) (*models.PasskeyUser, error) {
	rows, err := r.db.Query("SELECT keys FROM passkeys WHERE user_id = $1", userID)
	if err != nil {
		r.log.Error("Failed to query passkeys", err)
		return nil, err
	}
	defer rows.Close()

	var credentials []webauthn.Credential
	for rows.Next() {
		var keys string
		if err := rows.Scan(&keys); err != nil {
			r.log.Error("Failed to scan passkey row", err)
			return nil, err
		}
		var cred webauthn.Credential
		if err := json.Unmarshal([]byte(keys), &cred); err != nil {
			r.log.Error("Failed to deserialize credential", err)
			continue // skip invalid credentials
		}
		credentials = append(credentials, cred)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &models.PasskeyUser{
		ID:          []byte(strconv.Itoa(userID)),
		Name:        email,
		DisplayName: email,
		Credentials: credentials,
	}, nil
}

// SaveUser stores each of the user's credentials, replacing the stored copy
// of a credential that already exists (its sign counter changes on each login).
func (r *PasskeyRepository) SaveUser(user models.PasskeyUser) {
	userID, err := strconv.Atoi(string(user.ID))
	if err != nil {
		r.log.Error("Invalid user ID", err)
		return
	}

	existing, err := r.storedKeys(userID)
	if err != nil {
		r.log.Error("Failed to read stored passkeys", err)
		return
	}

	for _, cred := range user.Credentials {
		data, err := json.Marshal(cred)
		if err != nil {
			r.log.Error("Failed to serialize credential", err)
			continue
		}
		if rowID, ok := existing[string(cred.ID)]; ok {
			_, err = r.db.Exec("UPDATE passkeys SET keys = $1 WHERE id = $2", string(data), rowID)
		} else {
			_, err = r.db.Exec("INSERT INTO passkeys (user_id, keys) VALUES ($1, $2)", userID, string(data))
		}
		if err != nil {
			r.log.Error(fmt.Sprintf("Failed to save passkey for user %d", userID), err)
		}
	}
}

// storedKeys maps each stored credential ID to its passkeys row ID.
func (r *PasskeyRepository) storedKeys(userID int) (map[string]int, error) {
	rows, err := r.db.Query("SELECT id, keys FROM passkeys WHERE user_id = $1", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := map[string]int{}
	for rows.Next() {
		var id int
		var keys string
		if err := rows.Scan(&id, &keys); err != nil {
			return nil, err
		}
		var cred webauthn.Credential
		if json.Unmarshal([]byte(keys), &cred) == nil {
			result[string(cred.ID)] = id
		}
	}
	return result, rows.Err()
}
