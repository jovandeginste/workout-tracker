package app

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/cat-dealer/go-rand/v2"
	"github.com/jovandeginste/workout-tracker/v2/pkg/auth"
	"github.com/jovandeginste/workout-tracker/v2/pkg/database"
	"github.com/labstack/echo/v5"
)

const (
	oidcRequestTimeout = 15 * time.Second
	oidcStateKey       = "oidc_state"
	oidcNonceKey       = "oidc_nonce"
	oidcVerifierKey    = "oidc_verifier"
)

// oidcProvider is the part of auth.OIDC the app needs. Tests can substitute it.
type oidcProvider interface {
	LoginURL(ctx context.Context, state, nonce string) (string, string, error)
	Exchange(ctx context.Context, code, nonce, verifier string) (*auth.Identity, error)
}

func (a *App) configureOIDC() error {
	if !a.Config.OIDCEnabled {
		return nil
	}

	secret, err := readSecret(a.Config.OIDCClientSecret, a.Config.OIDCClientSecretFile)
	if err != nil {
		return fmt.Errorf("read oidc_client_secret_file: %w", err)
	}

	if err := validateAbsoluteURL(a.Config.OIDCLogoutURL); err != nil {
		return fmt.Errorf("oidc_logout_url: %w", err)
	}

	provider, err := auth.NewOIDCLazy(auth.OIDCConfig{
		Issuer:        a.Config.OIDCIssuer,
		ClientID:      a.Config.OIDCClientID,
		ClientSecret:  secret,
		Scopes:        splitList(a.Config.OIDCScopes),
		RedirectURL:   a.Config.OIDCRedirectURL,
		UsernameClaim: a.Config.OIDCUsernameClaim,
		NameClaim:     a.Config.OIDCNameClaim,
		GroupsClaim:   a.Config.OIDCGroupsClaim,
		RequiredGroup: a.Config.OIDCRequiredGroup,
		AdminGroup:    a.Config.OIDCAdminGroup,
	})
	if err != nil {
		return err
	}

	a.oidcAuth = provider

	a.logger.Info("OpenID Connect authentication enabled", "issuer", a.Config.OIDCIssuer)

	if !a.Config.RegistrationDisabled {
		a.logger.Warn("OpenID Connect is enabled but registration is not disabled; local registrations can shadow provider usernames")
	}

	return nil
}

func splitList(raw string) []string {
	return strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ' '
	})
}

// userOAuthLoginHandler starts the authorization-code flow.
func (a *App) userOAuthLoginHandler(c *echo.Context) error {
	if a.oidcAuth == nil {
		return a.redirectWithError(c, a.Reverse("user-login"), ErrLoginFailed)
	}

	state := rand.String(32, rand.GetAlphaNumericPool())
	nonce := rand.String(32, rand.GetAlphaNumericPool())

	ctx := c.Request().Context()

	loginCtx, cancel := context.WithTimeout(ctx, oidcRequestTimeout)
	defer cancel()

	loginURL, verifier, err := a.oidcAuth.LoginURL(loginCtx, state, nonce)
	if err != nil {
		a.logger.Error("OIDC login failed", "error", err)
		return a.redirectWithError(c, a.Reverse("user-login"), ErrLoginFailed)
	}

	a.sessionManager.Put(ctx, oidcStateKey, state)
	a.sessionManager.Put(ctx, oidcNonceKey, nonce)
	a.sessionManager.Put(ctx, oidcVerifierKey, verifier)

	return c.Redirect(http.StatusFound, loginURL)
}

// userOAuthCallbackHandler finishes the authorization-code flow.
func (a *App) userOAuthCallbackHandler(c *echo.Context) error {
	if a.oidcAuth == nil {
		return a.redirectWithError(c, a.Reverse("user-login"), ErrLoginFailed)
	}

	ctx := c.Request().Context()
	expected := a.sessionManager.PopString(ctx, oidcStateKey)
	nonce := a.sessionManager.PopString(ctx, oidcNonceKey)
	verifier := a.sessionManager.PopString(ctx, oidcVerifierKey)

	if expected == "" || subtle.ConstantTimeCompare([]byte(c.QueryParam("state")), []byte(expected)) != 1 {
		return a.redirectWithError(c, a.Reverse("user-login"), errors.New("oauth: invalid or expired state"))
	}

	if providerError := c.QueryParam("error"); providerError != "" {
		if description := c.QueryParam("error_description"); description != "" {
			return a.redirectWithError(c, a.Reverse("user-login"), fmt.Errorf("oauth: %s: %s", providerError, description))
		}

		return a.redirectWithError(c, a.Reverse("user-login"), fmt.Errorf("oauth: %s", providerError))
	}

	exchangeCtx, cancel := context.WithTimeout(ctx, oidcRequestTimeout)
	defer cancel()

	identity, err := a.oidcAuth.Exchange(exchangeCtx, c.QueryParam("code"), nonce, verifier)
	if err != nil {
		a.logger.Error("OIDC login failed", "error", err)
		return a.redirectWithError(c, a.Reverse("user-login"), ErrLoginFailed)
	}

	u, err := a.loginExternalUser(identity, externalLoginConfig{
		Source:        database.AuthSourceOIDC,
		AutoCreate:    a.Config.OIDCAutoCreate,
		DefaultActive: a.Config.OIDCDefaultActive,
		SyncAdmin:     a.Config.OIDCAdminGroup != "",
	})
	if err != nil {
		a.logger.Warn("OIDC login refused", "username", identity.Username, "error", err)
		return a.redirectWithError(c, a.Reverse("user-login"), ErrLoginFailed)
	}

	return a.finishLogin(c, u)
}
