package app

import (
	"errors"
	"fmt"
	"net"
	"slices"
	"strings"

	"github.com/jovandeginste/workout-tracker/v2/pkg/auth"
	"github.com/jovandeginste/workout-tracker/v2/pkg/database"
	"github.com/labstack/echo/v5"
)

var errNoProxyIdentity = errors.New("no identity header")

// proxyAuthConfig describes the headers a trusted reverse proxy may set.
type proxyAuthConfig struct {
	header        string
	nameHeader    string
	groupsHeader  string
	trusted       []*net.IPNet
	requiredGroup string
	adminGroup    string
	autoCreate    bool
	defaultActive bool
}

func (c *proxyAuthConfig) isTrusted(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}

	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}

	for _, network := range c.trusted {
		if network.Contains(ip) {
			return true
		}
	}

	return false
}

func (a *App) configureAuthProxy() error {
	if !a.Config.AuthProxyEnabled {
		return nil
	}

	trusted, err := parseNetworks(a.Config.AuthProxyTrustedProxies)
	if err != nil {
		return fmt.Errorf("auth_proxy_trusted_proxies: %w", err)
	}

	if len(trusted) == 0 {
		return errors.New("auth_proxy_enabled requires auth_proxy_trusted_proxies")
	}

	if a.Config.AuthProxyHeader == "" {
		return errors.New("auth_proxy_header is required")
	}

	if err := validateAbsoluteURL(a.Config.AuthProxyLogoutURL); err != nil {
		return fmt.Errorf("auth_proxy_logout_url: %w", err)
	}

	for _, network := range trusted {
		if ones, _ := network.Mask.Size(); ones == 0 {
			a.logger.Warn("auth_proxy_trusted_proxies trusts every address; keep the app behind the proxy", "network", network.String())
		}
	}

	a.authProxy = &proxyAuthConfig{
		header:        a.Config.AuthProxyHeader,
		nameHeader:    a.Config.AuthProxyNameHeader,
		groupsHeader:  a.Config.AuthProxyGroupsHeader,
		trusted:       trusted,
		requiredGroup: a.Config.AuthProxyRequiredGroup,
		adminGroup:    a.Config.AuthProxyAdminGroup,
		autoCreate:    a.Config.AuthProxyAutoCreate,
		defaultActive: a.Config.AuthProxyDefaultActive,
	}

	a.logger.Info("reverse-proxy authentication enabled", "header", a.Config.AuthProxyHeader)

	if !a.Config.RegistrationDisabled {
		a.logger.Warn("proxy authentication is enabled but registration is not disabled; local registrations can shadow proxy usernames")
	}

	return nil
}

// parseNetworks parses a comma-separated list of CIDRs or plain IP addresses.
func parseNetworks(raw string) ([]*net.IPNet, error) {
	var networks []*net.IPNet

	for _, item := range splitList(raw) {
		if ip := net.ParseIP(item); ip != nil {
			bits := 128
			if ip.To4() != nil {
				bits = 32
			}

			networks = append(networks, &net.IPNet{IP: ip, Mask: net.CIDRMask(bits, bits)})

			continue
		}

		_, network, err := net.ParseCIDR(item)
		if err != nil {
			return nil, fmt.Errorf("invalid CIDR %q: %w", item, err)
		}

		networks = append(networks, network)
	}

	return networks, nil
}

// loginWithProxy reads the identity headers of a trusted reverse proxy and logs
// the user in. The returned error is errNoProxyIdentity when no identity header
// is present.
func (a *App) loginWithProxy(c *echo.Context) (*database.User, error) {
	cfg := a.authProxy
	if cfg == nil {
		return nil, errNoProxyIdentity
	}

	if !cfg.isTrusted(c.Request().RemoteAddr) {
		return nil, fmt.Errorf("request from %s is not a trusted proxy", c.Request().RemoteAddr)
	}

	username := strings.TrimSpace(c.Request().Header.Get(cfg.header))
	if username == "" {
		return nil, errNoProxyIdentity
	}

	groups := splitHeaderList(c.Request().Header.Get(cfg.groupsHeader))
	if cfg.requiredGroup != "" && !slices.Contains(groups, cfg.requiredGroup) {
		return nil, errors.New("proxy user is not a member of the required group")
	}

	name := strings.TrimSpace(c.Request().Header.Get(cfg.nameHeader))
	if name == "" {
		name = username
	}

	identity := &auth.Identity{
		Username: username,
		Name:     name,
		Admin:    cfg.adminGroup != "" && slices.Contains(groups, cfg.adminGroup),
	}

	return a.loginExternalUser(identity, externalLoginConfig{
		Source:        database.AuthSourceProxy,
		AutoCreate:    cfg.autoCreate,
		DefaultActive: cfg.defaultActive,
		SyncAdmin:     cfg.adminGroup != "",
	})
}

func splitHeaderList(raw string) []string {
	var result []string

	for _, item := range strings.Split(raw, ",") {
		if item = strings.TrimSpace(item); item != "" {
			result = append(result, item)
		}
	}

	return result
}
