package helpers

import (
	"context"
	"net/http"

	"github.com/alexedwards/scs/v2"
	"github.com/invopop/ctxi18n"
	"github.com/invopop/ctxi18n/i18n"
	"github.com/jovandeginste/workout-tracker/v3/pkg/database"
	appversion "github.com/jovandeginste/workout-tracker/v3/pkg/version"
	"github.com/labstack/echo/v5"
)

func AppConfig(ctx context.Context) *database.Config {
	switch v := ctx.Value("config").(type) {
	case *database.Config:
		return v
	default:
		return nil
	}
}

func SessionManager(ctx context.Context) *scs.SessionManager {
	switch v := ctx.Value("sessionManager").(type) {
	case *scs.SessionManager:
		return v
	default:
		return nil
	}
}

func Version(ctx context.Context) *appversion.Version {
	switch v := ctx.Value("version").(type) {
	case *appversion.Version:
		return v
	default:
		return nil
	}
}

func Notices(ctx context.Context) []string {
	return popMessages(ctx, "notices")
}

func Errors(ctx context.Context) []string {
	return popMessages(ctx, "errors")
}

func popMessages(ctx context.Context, key string) []string {
	switch v := SessionManager(ctx).Pop(ctx, key).(type) {
	case string:
		if v == "" {
			return nil
		}

		return []string{v}
	case []string:
		return v
	default:
		return nil
	}
}

func appEcho(ctx context.Context) *echo.Echo {
	switch v := ctx.Value("echo").(type) {
	case *echo.Echo:
		return v
	default:
		return nil
	}
}

// Request returns the HTTP request for the current context, if available.
func Request(ctx context.Context) *http.Request {
	switch v := ctx.Value("request").(type) {
	case *http.Request:
		return v
	default:
		return nil
	}
}

func translator(ctx context.Context) *i18n.Locale {
	if t := ctxi18n.Locale(ctx); t != nil {
		return t
	}

	return ctxi18n.Match(string(ctxi18n.DefaultLocale))
}

func CurrentUser(ctx context.Context) *database.User {
	switch v := ctx.Value("user_info").(type) {
	case *database.User:
		return v
	default:
		return database.AnonymousUser()
	}
}

// Impersonator returns the admin impersonating the current user, if any.
func Impersonator(ctx context.Context) *database.User {
	if u, ok := ctx.Value("impersonator_info").(*database.User); ok {
		return u
	}

	return nil
}
