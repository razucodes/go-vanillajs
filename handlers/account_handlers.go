package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"razucodes.com/movieshub/data"
	"razucodes.com/movieshub/logger"
	"razucodes.com/movieshub/models"
	"razucodes.com/movieshub/token"
)

type contextKey string

const emailKey contextKey = "email"

// emailFromContext returns the email AuthMiddleware put in the request context.
func emailFromContext(r *http.Request) (string, bool) {
	email, ok := r.Context().Value(emailKey).(string)
	return email, ok
}

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	JWT     string `json:"jwt,omitempty"`
}

type AccountHandler struct {
	storage data.AccountStorage
	logger  *logger.Logger
}

func NewAccountHandler(storage data.AccountStorage, log *logger.Logger) *AccountHandler {
	return &AccountHandler{storage: storage, logger: log}
}

func (h *AccountHandler) writeJSONResponse(w http.ResponseWriter, data interface{}) error {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		h.logger.Error("Failed to encode response", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return err
	}
	return nil
}

func (h *AccountHandler) handleStorageError(w http.ResponseWriter, err error, context string) bool {
	if err == nil {
		return false
	}
	switch err {
	case data.ErrAuthenticationValidation, data.ErrUserAlreadyExists, data.ErrRegistrationValidation:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(AuthResponse{Success: false, Message: err.Error()})
	case data.ErrUserNotFound:
		http.Error(w, "User not found", http.StatusNotFound)
	default:
		h.logger.Error(context, err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
	return true
}

func (h *AccountHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("Failed to decode registration request", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	success, err := h.storage.Register(req.Name, req.Email, req.Password)
	if h.handleStorageError(w, err, "Failed to register user") {
		return
	}

	response := AuthResponse{
		Success: success,
		Message: "User registered successfully",
		JWT:     token.CreateJWT(models.User{Email: req.Email, Name: req.Name}, h.logger),
	}
	if err := h.writeJSONResponse(w, response); err == nil {
		h.logger.Info("Successfully registered user with email: " + req.Email)
	}
}

func (h *AccountHandler) Authenticate(w http.ResponseWriter, r *http.Request) {
	var req AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("Failed to decode authentication request", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	success, err := h.storage.Authenticate(req.Email, req.Password)
	if h.handleStorageError(w, err, "Failed to authenticate user") {
		return
	}

	response := AuthResponse{
		Success: success,
		Message: "User authenticated successfully",
		JWT:     token.CreateJWT(models.User{Email: req.Email}, h.logger),
	}
	if err := h.writeJSONResponse(w, response); err == nil {
		h.logger.Info("Successfully authenticated user with email: " + req.Email)
	}
}

// AuthMiddleware rejects requests without a valid "Authorization: Bearer <jwt>"
// header and puts the token's email in the request context.
func (h *AccountHandler) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenStr := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if tokenStr == "" {
			http.Error(w, "Missing authorization token", http.StatusUnauthorized)
			return
		}
		email, err := token.ValidateJWT(tokenStr, h.logger)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}
		ctx := context.WithValue(r.Context(), emailKey, email)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (h *AccountHandler) SaveToCollection(w http.ResponseWriter, r *http.Request) {
	var req struct {
		MovieID    int    `json:"movie_id"`
		Collection string `json:"collection"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("Failed to decode collection request", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	email, ok := emailFromContext(r)
	if !ok {
		http.Error(w, "Unable to retrieve email", http.StatusInternalServerError)
		return
	}

	success, err := h.storage.SaveCollection(models.User{Email: email}, req.MovieID, req.Collection)
	if h.handleStorageError(w, err, "Failed to save to collection") {
		return
	}

	response := AuthResponse{
		Success: success,
		Message: "Movie added to " + req.Collection + " successfully",
	}
	if err := h.writeJSONResponse(w, response); err == nil {
		h.logger.Info("Successfully saved movie to " + req.Collection)
	}
}

func (h *AccountHandler) GetFavorites(w http.ResponseWriter, r *http.Request) {
	h.sendCollection(w, r, func(u models.User) []models.Movie { return u.Favorites })
}

func (h *AccountHandler) GetWatchlist(w http.ResponseWriter, r *http.Request) {
	h.sendCollection(w, r, func(u models.User) []models.Movie { return u.Watchlist })
}

func (h *AccountHandler) sendCollection(w http.ResponseWriter, r *http.Request, pick func(models.User) []models.Movie) {
	email, ok := emailFromContext(r)
	if !ok {
		http.Error(w, "Unable to retrieve email", http.StatusInternalServerError)
		return
	}
	details, err := h.storage.GetAccountDetails(email)
	if h.handleStorageError(w, err, "Unable to retrieve collections") {
		return
	}
	h.writeJSONResponse(w, pick(details))
}
