package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

const (
	defaultOIDCUsernameClaim = "preferred_username"
	defaultOIDCNameClaim     = "name"
	defaultOIDCGroupsClaim   = "groups"
	oidcNameMaximumLength    = 64
)

// OIDCConfig contains the settings for an OpenID Connect provider.
type OIDCConfig struct {
	Issuer        string
	ClientID      string
	ClientSecret  string
	Scopes        []string
	RedirectURL   string
	UsernameClaim string
	NameClaim     string
	GroupsClaim   string
	RequiredGroup string
	AdminGroup    string
}

// OIDC authenticates users with an OpenID Connect provider through the
// authorization-code flow.
type OIDC struct {
	cfg    OIDCConfig
	oauth  oauth2.Config
	verify tokenVerifier
}

// tokenVerifier returns the nonce and the claims of a raw ID token.
type tokenVerifier func(ctx context.Context, rawIDToken string) (string, map[string]any, error)

// NewOIDC discovers the provider and returns an OIDC authenticator.
func NewOIDC(ctx context.Context, cfg OIDCConfig) (*OIDC, error) {
	if err := validateOIDCConfig(cfg); err != nil {
		return nil, err
	}

	cfg = normalizeOIDCConfig(cfg)

	provider, err := oidc.NewProvider(ctx, cfg.Issuer)
	if err != nil {
		return nil, fmt.Errorf("oidc discovery: %w", err)
	}

	verifier := provider.Verifier(&oidc.Config{ClientID: cfg.ClientID})

	o := &OIDC{
		cfg: cfg,
		oauth: oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			Endpoint:     provider.Endpoint(),
			RedirectURL:  cfg.RedirectURL,
			Scopes:       cfg.Scopes,
		},
	}
	o.verify = func(ctx context.Context, rawIDToken string) (string, map[string]any, error) {
		idToken, err := verifier.Verify(ctx, rawIDToken)
		if err != nil {
			return "", nil, err
		}

		claims := map[string]any{}
		if err := idToken.Claims(&claims); err != nil {
			return "", nil, err
		}

		return idToken.Nonce, claims, nil
	}

	return o, nil
}

// validateOIDCConfig checks the settings that are needed without contacting
// the provider.
func validateOIDCConfig(cfg OIDCConfig) error {
	if cfg.Issuer == "" || cfg.ClientID == "" {
		return errors.New("oidc_issuer and oidc_client_id are required")
	}

	if cfg.RedirectURL == "" {
		return errors.New("oidc_redirect_url is required")
	}

	return nil
}

func normalizeOIDCConfig(cfg OIDCConfig) OIDCConfig {
	if cfg.UsernameClaim == "" {
		cfg.UsernameClaim = defaultOIDCUsernameClaim
	}

	if cfg.NameClaim == "" {
		cfg.NameClaim = defaultOIDCNameClaim
	}

	if cfg.GroupsClaim == "" {
		cfg.GroupsClaim = defaultOIDCGroupsClaim
	}

	scopes := make([]string, 0, len(cfg.Scopes)+1)

	if len(cfg.Scopes) == 0 {
		cfg.Scopes = []string{"profile", "email"}
	}

	for _, scope := range cfg.Scopes {
		if scope != "" && !slices.Contains(scopes, scope) {
			scopes = append(scopes, scope)
		}
	}

	if !slices.Contains(scopes, oidc.ScopeOpenID) {
		scopes = append([]string{oidc.ScopeOpenID}, scopes...)
	}

	cfg.Scopes = scopes

	return cfg
}

// LoginURL returns the provider URL the browser must visit to sign in, and the
// PKCE verifier that Exchange needs.
func (o *OIDC) LoginURL(state, nonce string) (string, string) {
	verifier := oauth2.GenerateVerifier()

	return o.oauth.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.AccessTypeOnline,
		oauth2.S256ChallengeOption(verifier)), verifier
}

// Exchange trades the authorization code for an identity, verifying the ID
// token and the nonce.
func (o *OIDC) Exchange(ctx context.Context, code, nonce, verifier string) (*Identity, error) {
	token, err := o.oauth.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return nil, fmt.Errorf("oidc code exchange: %w", err)
	}

	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok || rawIDToken == "" {
		return nil, errors.New("oidc: response has no id_token")
	}

	gotNonce, claims, err := o.verify(ctx, rawIDToken)
	if err != nil {
		return nil, fmt.Errorf("oidc id_token: %w", err)
	}

	if subtle.ConstantTimeCompare([]byte(gotNonce), []byte(nonce)) != 1 {
		return nil, errors.New("oidc: nonce mismatch")
	}

	return o.identity(claims)
}

func (o *OIDC) identity(claims map[string]any) (*Identity, error) {
	username := claimString(claims, o.cfg.UsernameClaim)
	if username == "" {
		username = claimString(claims, "email")
	}

	if username == "" {
		username = claimString(claims, "sub")
	}

	if username == "" {
		return nil, ErrInvalidCredentials
	}

	name := claimString(claims, o.cfg.NameClaim)
	if name == "" {
		name = username
	}

	if len([]rune(name)) > oidcNameMaximumLength {
		name = string([]rune(name)[:oidcNameMaximumLength])
	}

	groups := claimStrings(claims[o.cfg.GroupsClaim])
	if o.cfg.RequiredGroup != "" && !slices.Contains(groups, o.cfg.RequiredGroup) {
		return nil, ErrInvalidCredentials
	}

	return &Identity{
		Username: username,
		Name:     name,
		Admin:    o.cfg.AdminGroup != "" && slices.Contains(groups, o.cfg.AdminGroup),
	}, nil
}

func claimString(claims map[string]any, name string) string {
	value, ok := claims[name].(string)
	if !ok {
		return ""
	}

	return strings.TrimSpace(value)
}

func claimStrings(value any) []string {
	switch v := value.(type) {
	case []string:
		return v
	case []any:
		result := make([]string, 0, len(v))

		for _, item := range v {
			if s, ok := item.(string); ok && s != "" {
				result = append(result, s)
			}
		}

		return result
	case string:
		return strings.FieldsFunc(v, func(r rune) bool {
			return r == ',' || r == ' '
		})
	default:
		return nil
	}
}
