package app

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/jovandeginste/workout-tracker/v3/pkg/auth"
	"github.com/jovandeginste/workout-tracker/v3/pkg/database"
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

const externalNameMaximumLength = 64

// ConfigureAuthentication sets up the optional external authentication
// providers: LDAP, OpenID Connect and a trusted reverse proxy.
func (a *App) ConfigureAuthentication() error {
	if err := a.configureLDAP(); err != nil {
		return err
	}

	if err := a.configureOIDC(); err != nil {
		return err
	}

	if err := a.configureAuthProxy(); err != nil {
		return err
	}

	if a.Config.LocalLoginDisabled && a.ldapAuth == nil && a.oidcAuth == nil && a.authProxy == nil {
		a.logger.Warn("local login is disabled and no external authentication is configured; no one can sign in")
	}

	return nil
}

func (a *App) configureLDAP() error {
	if !a.Config.LDAPEnabled {
		return nil
	}

	password, err := readSecret(a.Config.LDAPBindPassword, a.Config.LDAPBindPasswordFile)
	if err != nil {
		return fmt.Errorf("read ldap_bind_password_file: %w", err)
	}

	authenticator, err := auth.NewLDAP(auth.LDAPConfig{
		URL:                a.Config.LDAPURL,
		StartTLS:           a.Config.LDAPStartTLS,
		InsecureSkipVerify: a.Config.LDAPInsecureSkipVerify,
		CAFile:             a.Config.LDAPCAFile,
		BindDN:             a.Config.LDAPBindDN,
		BindPassword:       password,
		UserDN:             a.Config.LDAPUserDN,
		BaseDN:             a.Config.LDAPBaseDN,
		UserFilter:         a.Config.LDAPUserFilter,
		UsernameAttribute:  a.Config.LDAPUsernameAttribute,
		NameAttribute:      a.Config.LDAPNameAttribute,
		RequiredGroup:      a.Config.LDAPRequiredGroup,
		AdminGroup:         a.Config.LDAPAdminGroup,
		Timeout:            time.Duration(a.Config.LDAPTimeoutSeconds) * time.Second,
	})
	if err != nil {
		return err
	}

	a.ldapAuth = authenticator

	a.logger.Info("LDAP authentication enabled", "url", a.Config.LDAPURL)

	if a.Config.LDAPInsecureSkipVerify {
		a.logger.Warn("LDAP TLS certificate verification is disabled")
	}

	if !a.Config.LDAPStartTLS && strings.HasPrefix(strings.ToLower(a.Config.LDAPURL), "ldap://") {
		a.logger.Warn("LDAP connection is not encrypted; credentials are sent in clear text")
	}

	if !a.Config.RegistrationDisabled {
		a.logger.Warn("LDAP is enabled but registration is not disabled; local registrations can shadow LDAP usernames")
	}

	return nil
}

// readSecret returns the inline value, or reads the file when no inline value
// is configured.
func readSecret(value, filename string) (string, error) {
	if value != "" || filename == "" {
		return value, nil
	}

	content, err := os.ReadFile(filename)
	if err != nil {
		return "", err
	}

	return strings.TrimRight(string(content), "\r\n"), nil
}

// validateAbsoluteURL checks an optional redirect target, so a typo cannot turn
// a sign-out into an unexpected redirect.
func validateAbsoluteURL(raw string) error {
	if raw == "" {
		return nil
	}

	u, err := url.Parse(raw)
	if err != nil {
		return err
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("must be an absolute http(s) URL")
	}

	if u.Host == "" {
		return errors.New("must be an absolute URL")
	}

	return nil
}

func (a *App) loginWithLDAP(c *echo.Context, username, password string) (*database.User, error) {
	if a.ldapAuth == nil {
		return nil, ErrLoginFailed
	}

	identity, err := a.ldapAuth.Authenticate(c.Request().Context(), username, password)
	if err != nil {
		a.logger.Warn("LDAP authentication failed", "username", username, "error", err)

		return nil, ErrLoginFailed
	}

	return a.loginExternalUser(identity, externalLoginConfig{
		Source:        database.AuthSourceLDAP,
		AutoCreate:    a.Config.LDAPAutoCreate,
		DefaultActive: a.Config.LDAPDefaultActive,
		SyncAdmin:     a.Config.LDAPAdminGroup != "",
	})
}

// externalLoginConfig describes how an identity from a trusted external source
// maps onto an app user.
type externalLoginConfig struct {
	Source        string
	AutoCreate    bool
	DefaultActive bool
	SyncAdmin     bool
}

// loginExternalUser logs in the identity, creating the app user when allowed.
// It never links an existing account from another auth source.
func (a *App) loginExternalUser(identity *auth.Identity, cfg externalLoginConfig) (*database.User, error) {
	identity.Name = truncateName(identity.Name)

	u, err := a.findExternalUser(identity, cfg.Source)
	if err == nil {
		return a.updateExternalUser(u, identity, cfg)
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		a.logger.Error("external login: lookup user", "source", cfg.Source, "error", err)

		return nil, ErrLoginFailed
	}

	if !cfg.AutoCreate {
		a.logger.Warn("external login for unknown user; auto-create is disabled", "source", cfg.Source, "username", identity.Username)

		return nil, ErrLoginFailed
	}

	return a.createExternalUser(identity, cfg)
}

func (a *App) findExternalUser(identity *auth.Identity, source string) (*database.User, error) {
	u, err := database.GetUser(a.db, identity.Username)
	if errors.Is(err, gorm.ErrRecordNotFound) && source == database.AuthSourceLDAP {
		u, err = database.GetUserFold(a.db, identity.Username)
	}

	return u, err
}

func (a *App) createExternalUser(identity *auth.Identity, cfg externalLoginConfig) (*database.User, error) {
	u := &database.User{
		UserData: database.UserData{
			Username:   identity.Username,
			Name:       identity.Name,
			AuthSource: cfg.Source,
			Active:     cfg.DefaultActive,
			Admin:      identity.Admin,
		},
	}

	applyUserDefaults(u)
	u.Profile.User = u

	if err := u.Create(a.db); err != nil {
		if !errors.Is(err, gorm.ErrDuplicatedKey) {
			a.logger.Error("external login: create user", "source", cfg.Source, "error", err)

			return nil, ErrLoginFailed
		}

		u, err = a.findExternalUser(identity, cfg.Source)
		if err != nil {
			a.logger.Error("external login: reload user after duplicate", "source", cfg.Source, "error", err)

			return nil, ErrLoginFailed
		}

		return a.updateExternalUser(u, identity, cfg)
	}

	if !u.IsActive() {
		return nil, ErrLoginFailed
	}

	return u, nil
}

func (a *App) updateExternalUser(u *database.User, identity *auth.Identity, cfg externalLoginConfig) (*database.User, error) {
	if u.AuthSource != cfg.Source {
		a.logger.Warn("external login refused for account with another auth source", "source", cfg.Source, "auth_source", u.AuthSource, "username", u.Username)

		return nil, ErrLoginFailed
	}

	if !u.IsActive() {
		return nil, ErrLoginFailed
	}

	changed := false

	if u.Name != identity.Name {
		u.Name = identity.Name
		changed = true
	}

	if cfg.SyncAdmin && u.Admin != identity.Admin {
		u.Admin = identity.Admin
		changed = true
	}

	if changed {
		if err := u.Save(a.db); err != nil {
			a.logger.Error("external login: update user", "source", cfg.Source, "error", err)

			return nil, ErrLoginFailed
		}
	}

	return u, nil
}

func truncateName(name string) string {
	if len([]rune(name)) <= externalNameMaximumLength {
		return name
	}

	return string([]rune(name)[:externalNameMaximumLength])
}

func (a *App) finishLogin(c *echo.Context, u *database.User) error {
	ctx := c.Request().Context()
	a.sessionManager.Remove(ctx, impersonateSessionKey)
	a.sessionManager.Put(ctx, "username", u.Username)

	if err := a.createToken(u, c); err != nil {
		a.logger.Error("login: create token", "error", err)
		return a.redirectWithError(c, a.Reverse("user-login"), ErrLoginFailed)
	}

	return c.Redirect(http.StatusFound, a.Reverse("dashboard"))
}
