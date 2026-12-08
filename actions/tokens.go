package actions

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/cache"
	"go.laravel.com/model"

	"app/models"
)

const loginCodeLifetime = time.Minute

// IssueToken creates an access token for one of the user's devices and returns
// the plain-text token, which is never stored and can't be shown again.
func IssueToken(ctx context.Context, user *models.User, device string) (string, error) {
	plain := rand.Text()

	token := models.AccessToken{UserID: user.ID, Name: device, Token: hashToken(plain)}
	if err := model.Create(ctx, &token); err != nil {
		return "", err
	}

	return plain, nil
}

// TokenOwner returns the user a plain-text token belongs to, or nil when no
// token matches.
func TokenOwner(ctx context.Context, plain string) (*models.User, error) {
	if plain == "" {
		return nil, nil
	}

	token, err := model.Query[models.AccessToken]().With("user").WhereEq("token", hashToken(plain)).First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return token.User, nil
}

func RevokeToken(ctx context.Context, plain string) error {
	_, err := model.Query[models.AccessToken]().WhereEq("token", hashToken(plain)).Delete(ctx)

	return err
}

// RevokeOtherTokens logs the user out on every device except the one holding
// the plain-text token current.
func RevokeOtherTokens(ctx context.Context, user *models.User, current string) error {
	_, err := model.Query[models.AccessToken]().
		WhereEq("user_id", user.ID).
		WhereNe("token", hashToken(current)).
		Delete(ctx)

	return err
}

func RevokeAllTokens(ctx context.Context, user *models.User) error {
	_, err := model.Query[models.AccessToken]().WhereEq("user_id", user.ID).Delete(ctx)

	return err
}

// IssueLoginCode returns a single-use code, valid for a minute, that the client
// exchanges for an access token after a social login. Social login finishes in
// the browser, so the code keeps the token itself out of the redirect URL.
func IssueLoginCode(ctx context.Context, user *models.User) (string, error) {
	code := rand.Text()
	if err := cache.Put(ctx, loginCodeKey(code), user.ID, loginCodeLifetime); err != nil {
		return "", err
	}

	return code, nil
}

// RedeemLoginCode spends a login code and returns its user, or nil when the
// code is unknown, used, or expired.
func RedeemLoginCode(ctx context.Context, code string) (*models.User, error) {
	id, ok, err := cache.Pull[int64](ctx, loginCodeKey(code))
	if err != nil || !ok {
		return nil, err
	}

	user, err := model.Find[models.User](ctx, id)

	return auth.Found(&user, err)
}

// TokenMatches reports whether plain hashes to the stored token.
func TokenMatches(token *models.AccessToken, plain string) bool {
	if plain == "" {
		return false
	}

	return subtle.ConstantTimeCompare([]byte(token.Token), []byte(hashToken(plain))) == 1
}

func loginCodeKey(code string) string {
	return "social-login-code:" + hashToken(code)
}

func hashToken(plain string) string {
	sum := sha256.Sum256([]byte(plain))

	return hex.EncodeToString(sum[:])
}
