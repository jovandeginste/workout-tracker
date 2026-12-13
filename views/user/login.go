package user

import (
	"context"

	"github.com/invopop/ctxi18n/i18n"
	"github.com/jovandeginste/workout-tracker/v2/pkg/database"
)

// oidcButtonLabel is the text on the OpenID Connect button: the configured
// override when there is one, the translated default otherwise.
func oidcButtonLabel(ctx context.Context, ac *database.Config) string {
	if ac.OIDCButtonText != "" {
		return ac.OIDCButtonText
	}

	return i18n.T(ctx, "user.auth.oidc-button", ac.OIDCName)
}
