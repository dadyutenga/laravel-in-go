package actions

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// SendVerificationLink emails an unverified user a link to the client's
// verify-email screen, which calls the signed verification.verify route.
func SendVerificationLink(r *web.Request, user *models.User) error {
	return auth.SendVerificationLinkWith(r, user, func(ctx context.Context, user *models.User, link string) error {
		clientLink, err := services.From(ctx).Frontend.Mirror(link)
		if err != nil {
			return err
		}

		return mail.To(user).Queue(ctx, auth.VerificationEmail{URL: clientLink})
	})
}

// SendResetLink emails the account with this address, if there is one, a link
// to the client's reset-password screen.
func SendResetLink(r *web.Request, email string) error {
	return auth.SendResetLinkWith(r, email, func(ctx context.Context, user *models.User, link string) error {
		clientLink, err := services.From(ctx).Frontend.Mirror(link)
		if err != nil {
			return err
		}

		return mail.To(user).Queue(ctx, auth.ResetPasswordEmail{URL: clientLink})
	})
}

// ChangePassword stores a new password and logs the user out on every device
// except the one holding the plain-text token current.
func ChangePassword(ctx context.Context, user *models.User, password, current string) error {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, user, db.Values{"password": hashed}); err != nil {
			return err
		}

		return RevokeOtherTokens(ctx, user, current)
	})
}

// FindOrCreateSocialUser returns the user a provider's profile belongs to,
// linking an existing account by its verified email address or creating a new
// one. It returns nil when the provider didn't verify the email address.
func FindOrCreateSocialUser(ctx context.Context, profile *social.Profile) (*models.User, error) {
	linked, err := model.Query[models.User]().
		WhereEq("provider", profile.Provider).
		WhereEq("provider_id", profile.ID).
		First(ctx)
	if err == nil {
		return &linked, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	email := strings.ToLower(profile.VerifiedEmail())
	if email == "" {
		return nil, nil
	}

	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return createSocialUser(ctx, profile, email)
	}
	if err != nil {
		return nil, err
	}

	return &user, linkSocialAccount(ctx, &user, profile)
}

func createSocialUser(ctx context.Context, profile *social.Profile, email string) (*models.User, error) {
	now := date.Now(ctx)
	user := models.User{
		Name:            cmp.Or(profile.Name, email),
		Email:           email,
		EmailVerifiedAt: &now,
		Provider:        &profile.Provider,
		ProviderID:      &profile.ID,
	}

	return &user, model.Create(ctx, &user)
}

// linkSocialAccount ties an existing account to the provider, unless another
// provider already holds it. An account whose address was never verified may
// have been registered by someone else with the owner's email, so it loses its
// password and every device that used it.
func linkSocialAccount(ctx context.Context, user *models.User, profile *social.Profile) error {
	unverified := user.EmailVerifiedAt == nil

	values := db.Values{}
	if user.Provider == nil {
		values["provider"] = profile.Provider
		values["provider_id"] = profile.ID
	}
	if unverified {
		values["password"] = nil
		values["email_verified_at"] = date.Now(ctx)
	}
	if len(values) == 0 {
		return nil
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if unverified {
			if err := RevokeAllTokens(ctx, user); err != nil {
				return err
			}
		}

		return model.Update(ctx, user, values)
	})
}
