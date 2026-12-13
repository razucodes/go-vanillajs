package token

import (
	"errors"
	"os"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"razucodes.com/movieshub/logger"
	"razucodes.com/movieshub/models"
)

var (
	secretOnce sync.Once
	secret     string
)

// GetJWTSecret reads JWT_SECRET from the environment, falling back to a
// development secret (logged once) when it is not set.
func GetJWTSecret(log *logger.Logger) string {
	secretOnce.Do(func() {
		secret = os.Getenv("JWT_SECRET")
		if secret == "" {
			secret = "default-secret-for-dev"
			log.Info("JWT_SECRET not set, using default development secret")
		}
	})
	return secret
}

// CreateJWT signs a token for the user that expires in 72 hours.
func CreateJWT(user models.User, log *logger.Logger) string {
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":    user.ID,
		"email": user.Email,
		"name":  user.Name,
		"exp":   time.Now().Add(72 * time.Hour).Unix(),
	})
	tokenString, err := t.SignedString([]byte(GetJWTSecret(log)))
	if err != nil {
		log.Error("Failed to sign JWT", err)
		return ""
	}
	return tokenString
}

// ValidateJWT checks the token's signature and expiry and returns the email claim.
func ValidateJWT(tokenString string, log *logger.Logger) (string, error) {
	t, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(GetJWTSecret(log)), nil
	})
	if err != nil || !t.Valid {
		return "", errors.New("invalid token")
	}
	claims, ok := t.Claims.(jwt.MapClaims)
	if !ok {
		return "", errors.New("invalid token claims")
	}
	email, ok := claims["email"].(string)
	if !ok || email == "" {
		return "", errors.New("email not found in token")
	}
	return email, nil
}
