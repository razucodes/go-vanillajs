package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-webauthn/webauthn/webauthn"
	"razucodes.com/movieshub/data"
	"razucodes.com/movieshub/logger"
	"razucodes.com/movieshub/models"
	"razucodes.com/movieshub/token"
)

const sessionCookie = "sid"

type WebAuthnHandler struct {
	storage  data.PasskeyStore
	logger   *logger.Logger
	webauthn *webauthn.WebAuthn
}

func NewWebAuthnHandler(storage data.PasskeyStore, logger *logger.Logger, w *webauthn.WebAuthn) *WebAuthnHandler {
	return &WebAuthnHandler{storage: storage, logger: logger, webauthn: w}
}

func (h *WebAuthnHandler) writeJSONResponse(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		h.logger.Error("Failed to encode response", err)
	}
}

// startSession stores the WebAuthn ceremony data and gives the browser a
// cookie pointing to it, sent back only to the /api/passkey/ endpoints.
func (h *WebAuthnHandler) startSession(w http.ResponseWriter, r *http.Request, session *webauthn.SessionData) bool {
	sid, err := h.storage.GenSessionID()
	if err != nil {
		h.logger.Error("Can't generate session id", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return false
	}
	h.storage.SaveSession(sid, *session)
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    sid,
		Path:     "/api/passkey/",
		MaxAge:   300,
		Secure:   r.TLS != nil,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
	return true
}

// endSession returns the stored ceremony data and removes it, so each
// challenge can be answered only once.
func (h *WebAuthnHandler) endSession(w http.ResponseWriter, r *http.Request) (webauthn.SessionData, bool) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		h.logger.Error("Missing passkey session cookie", err)
		http.Error(w, "Passkey session expired, please try again", http.StatusBadRequest)
		return webauthn.SessionData{}, false
	}
	session, ok := h.storage.GetSession(cookie.Value)
	h.storage.DeleteSession(cookie.Value)
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/api/passkey/", MaxAge: -1})
	if !ok {
		http.Error(w, "Passkey session expired, please try again", http.StatusBadRequest)
		return webauthn.SessionData{}, false
	}
	return session, true
}

// WebAuthnRegistrationBeginHandler sends the options for creating a passkey
// for the logged-in user (behind AuthMiddleware).
func (h *WebAuthnHandler) WebAuthnRegistrationBeginHandler(w http.ResponseWriter, r *http.Request) {
	email, ok := emailFromContext(r)
	if !ok {
		http.Error(w, "Unable to retrieve email", http.StatusInternalServerError)
		return
	}
	user, err := h.storage.GetUserByEmail(email)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	options, session, err := h.webauthn.BeginRegistration(user)
	if err != nil {
		h.logger.Error("Can't begin WebAuthn registration", err)
		http.Error(w, "Can't begin passkey registration", http.StatusInternalServerError)
		return
	}
	if h.startSession(w, r, session) {
		h.writeJSONResponse(w, options)
	}
}

// WebAuthnRegistrationEndHandler verifies the new passkey and stores it.
func (h *WebAuthnHandler) WebAuthnRegistrationEndHandler(w http.ResponseWriter, r *http.Request) {
	email, ok := emailFromContext(r)
	if !ok {
		http.Error(w, "Unable to retrieve email", http.StatusInternalServerError)
		return
	}
	session, ok := h.endSession(w, r)
	if !ok {
		return
	}
	user, err := h.storage.GetUserByEmail(email)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	credential, err := h.webauthn.FinishRegistration(user, session, r)
	if err != nil {
		h.logger.Error("Couldn't finish the WebAuthn registration", err)
		http.Error(w, "Couldn't finish passkey registration", http.StatusBadRequest)
		return
	}

	user.AddCredential(credential)
	h.storage.SaveUser(*user)
	h.writeJSONResponse(w, map[string]bool{"success": true})
}

// WebAuthnAuthenticationBeginHandler sends the login challenge for the
// passkeys of the given email.
func (h *WebAuthnHandler) WebAuthnAuthenticationBeginHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	user, err := h.storage.GetUserByEmail(req.Email)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	options, session, err := h.webauthn.BeginLogin(user)
	if err != nil {
		// Also the case when the user has no passkeys yet
		h.logger.Error("Couldn't start a passkey login", err)
		http.Error(w, "No passkey found for this account", http.StatusNotFound)
		return
	}
	if h.startSession(w, r, session) {
		h.writeJSONResponse(w, options)
	}
}

// WebAuthnAuthenticationEndHandler verifies the signed challenge and, on
// success, returns a JWT just like a password login.
func (h *WebAuthnHandler) WebAuthnAuthenticationEndHandler(w http.ResponseWriter, r *http.Request) {
	session, ok := h.endSession(w, r)
	if !ok {
		return
	}
	userID, err := strconv.Atoi(string(session.UserID))
	if err != nil {
		http.Error(w, "Invalid session data", http.StatusBadRequest)
		return
	}
	user, err := h.storage.GetUserByID(userID)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	credential, err := h.webauthn.FinishLogin(user, session, r)
	if err != nil {
		h.logger.Error("Couldn't finish passkey login", err)
		http.Error(w, "Passkey login failed", http.StatusUnauthorized)
		return
	}
	if credential.Authenticator.CloneWarning {
		h.logger.Error("Passkey clone warning for "+user.Name, nil)
		http.Error(w, "Passkey login failed", http.StatusUnauthorized)
		return
	}

	// Store the updated sign counter
	user.UpdateCredential(credential)
	h.storage.SaveUser(*user)

	h.logger.Info("Passkey login for " + user.Name)
	h.writeJSONResponse(w, AuthResponse{
		Success: true,
		Message: "User authenticated successfully",
		JWT:     token.CreateJWT(models.User{ID: userID, Email: user.Name}, h.logger),
	})
}
