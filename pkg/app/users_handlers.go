package app

import (
	"errors"
	"net/http"
	"strings"

	"github.com/jovandeginste/workout-tracker/v3/pkg/database"
	"github.com/jovandeginste/workout-tracker/v3/views/user"
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

var ErrLoginFailed = errors.New("username or password incorrect")

// userRegisterRequest contains the only fields a visitor may set when
// registering. Building the database.User server-side prevents the request
// from addressing existing user or profile rows through bound identifiers.
type userRegisterRequest struct {
	Username string `form:"username" json:"username"`
	Name     string `form:"name" json:"name"`
	Password string `form:"password" json:"password"`
}

func (a *App) addRoutesUsers(g *echo.Group) {
	usersGroup := g.Group("/users")
	a.GET(usersGroup, "/suggest", a.userSuggestHandler, "user-suggest")
	a.GET(usersGroup, "/:id", a.userShowHandler, "user-show")
}

// userSuggestHandler returns the users matching the (partial) username, for the
// autocomplete of the username filters.
func (a *App) userSuggestHandler(c *echo.Context) error {
	users, err := database.GetUsers(a.db)
	if err != nil {
		return c.NoContent(http.StatusInternalServerError)
	}

	return Render(c, http.StatusOK, user.Suggestions(filterUsers(users, c.QueryParam("username"))))
}

const userSuggestionLimit = 20

func filterUsers(users []*database.User, query string) []*database.User {
	query = strings.ToLower(strings.TrimSpace(query))

	matches := make([]*database.User, 0, len(users))

	for _, u := range users {
		if query != "" &&
			!strings.Contains(strings.ToLower(u.Username), query) &&
			!strings.Contains(strings.ToLower(u.Name), query) {
			continue
		}

		matches = append(matches, u)

		if len(matches) == userSuggestionLimit {
			break
		}
	}

	return matches
}

// userSigninHandler will be executed after SignInForm submission.
func (a *App) userSigninHandler(c *echo.Context) error {
	u, err := a.authenticateUser(c, c.FormValue("username"), c.FormValue("password"))
	if err != nil {
		return a.redirectWithError(c, a.Reverse("user-login"), ErrLoginFailed)
	}

	return a.finishLogin(c, u)
}

// authenticateUser returns the app user for a username and password, checking
// local credentials or the directory depending on the account's source.
func (a *App) authenticateUser(c *echo.Context, username, password string) (*database.User, error) {
	storedUser, err := database.GetUser(a.db, username)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		a.logger.Error("login: lookup user", "error", err)

		return nil, err
	}

	// LDAP usernames are case-insensitive. Only fall back to a folded lookup
	// for LDAP accounts; local usernames keep their exact-match behaviour.
	if storedUser == nil {
		storedUser, err = database.GetUserFold(a.db, username)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			a.logger.Error("login: folded lookup user", "error", err)

			return nil, err
		}
	}

	switch {
	case storedUser != nil && storedUser.AuthSource == database.AuthSourceLDAP:
		return a.loginWithLDAP(c, storedUser.Username, password)
	case storedUser != nil && storedUser.IsExternal():
		// OpenID Connect and proxy accounts have no local password.
		return nil, ErrLoginFailed
	case storedUser != nil:
		if a.Config.LocalLoginDisabled {
			return nil, ErrLoginFailed
		}

		if !storedUser.ValidLogin(password) {
			return nil, ErrLoginFailed
		}

		return storedUser, nil
	case a.ldapAuth == nil:
		return nil, ErrLoginFailed
	default:
		return a.loginUnknownLDAPUser(c, username, password)
	}
}

// loginUnknownLDAPUser tries the directory for a username the app does not
// know, unless new accounts are not created automatically.
func (a *App) loginUnknownLDAPUser(c *echo.Context, username, password string) (*database.User, error) {
	// Refuse a case variant of an existing local account, so its password is
	// never offered to the directory. When new accounts are not created
	// automatically, skip the directory altogether: the user can never sign
	// in and the bind could trigger a lockout policy.
	local, err := database.GetLocalUserFold(a.db, username)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		a.logger.Error("login: folded lookup user", "error", err)

		return nil, ErrLoginFailed
	}

	if local != nil || !a.Config.LDAPAutoCreate {
		return nil, ErrLoginFailed
	}

	return a.loginWithLDAP(c, username, password)
}

// userSignoutHandler will log a user out
func (a *App) userSignoutHandler(c *echo.Context) error {
	u := a.getAuthenticatedUser(c)

	a.clearTokenCookie(c)

	if err := a.sessionManager.Destroy(c.Request().Context()); err != nil {
		return a.redirectWithError(c, a.Reverse("user-login"), err)
	}

	// Only hand the logout to the provider the user actually signed in with.
	target := a.Reverse("user-login")

	switch u.AuthSource {
	case database.AuthSourceProxy:
		if a.Config.AuthProxyLogoutURL != "" {
			target = a.Config.AuthProxyLogoutURL
		}
	case database.AuthSourceOIDC:
		if a.Config.OIDCLogoutURL != "" {
			target = a.Config.OIDCLogoutURL
		}
	}

	return c.Redirect(http.StatusFound, target)
}

// userRegisterHandler will be executed after registration submission.
func (a *App) userRegisterHandler(c *echo.Context) error {
	if a.Config.RegistrationDisabled || a.Config.LocalLoginDisabled {
		return a.redirectWithError(c, a.Reverse("user-login"), errors.New("registration is disabled"))
	}

	// Parse the submitted data into a restricted DTO, then build the user
	// server-side. Never bind the full User or Profile from the request.
	req := userRegisterRequest{}
	if err := c.Bind(&req); err != nil {
		return a.redirectWithError(c, a.Reverse("user-login"), err)
	}

	u := &database.User{
		UserData: database.UserData{
			Username:   req.Username,
			Name:       req.Name,
			AuthSource: database.AuthSourceLocal,
		},
	}

	if err := u.SetPassword(req.Password); err != nil {
		return a.redirectWithError(c, a.Reverse("user-login"), err)
	}

	applyUserDefaults(u)
	// ensure user is not admin and not active by default
	u.Admin = false
	u.Active = false

	if err := u.Create(a.db); err != nil {
		return a.redirectWithError(c, a.Reverse("user-login"), err)
	}

	a.addNoticeT(c, "user.auth.activation-needed")

	return c.Redirect(http.StatusFound, a.Reverse("user-login"))
}

func applyUserDefaults(u *database.User) {
	u.Profile.Theme = BrowserTheme
	u.Profile.TotalsShow = database.WorkoutTypeList{DefaultTotalsShow}
	u.Profile.Language = BrowserLanguage
	u.Profile.RouteSegmentConfig.TrendPeriod = database.DefaultRouteSegmentTrendPeriod
	u.Profile.RouteSegmentConfig.TrendBreakDetection = true
}

func (a *App) userShowHandler(c *echo.Context) error {
	u, err := a.getUser(c)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("dashboard"), err)
	}

	viewer := a.getCurrentUser(c)

	return Render(c, http.StatusOK, user.Show(u, nil, nil, viewer))
}
