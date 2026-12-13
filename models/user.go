package models

import "time"

type User struct {
	ID             int        `json:"id"`
	Name           string     `json:"name"`
	Email          string     `json:"email"`
	PasswordHashed string     `json:"-"`
	LastLogin      *time.Time `json:"last_login,omitempty"`
	Favorites      []Movie    `json:"favorites"`
	Watchlist      []Movie    `json:"watchlist"`
}
