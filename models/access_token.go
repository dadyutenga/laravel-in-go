package models

import (
	"time"

	"go.laravel.com/auth"
)

// AccessToken is an API bearer token issued to one of a user's devices. Token
// holds the SHA-256 hash of the plain-text token, which only its device knows.
type AccessToken struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Name      string    `json:"name"`
	Token     string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func DeleteAccessToken(token *AccessToken) auth.Ability[User] {
	return func(user *User) error {
		if user.ID != token.UserID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
