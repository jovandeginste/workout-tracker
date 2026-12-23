package app

import (
	"os"
	"strings"

	"github.com/jovandeginste/workout-tracker/v3/pkg/database"
	"github.com/spf13/viper"
)

func (a *App) ReadConfiguration() error {
	viper.Reset()

	viper.SetConfigName("workout-tracker")
	viper.AddConfigPath(".")
	viper.SetEnvPrefix("WT")

	viper.SetDefault("bind", "[::]:8080")
	viper.SetDefault("web_root", "")
	viper.SetDefault("logging", true)
	viper.SetDefault("debug", false)
	viper.SetDefault("offline", false)
	viper.SetDefault("compress", true)
	viper.SetDefault("swagger_enabled", false)
	viper.SetDefault("database_driver", "sqlite")
	viper.SetDefault("dsn", "./database.db")
	viper.SetDefault("registration_disabled", false)
	viper.SetDefault("socials_disabled", false)
	viper.SetDefault("auto_import_enabled", false)
	viper.SetDefault("login_custom_text", "")
	viper.SetDefault("local_login_disabled", false)
	viper.SetDefault("worker_delay_seconds", 60)

	viper.SetDefault("ldap_enabled", false)
	viper.SetDefault("ldap_start_tls", false)
	viper.SetDefault("ldap_insecure_skip_verify", false)
	viper.SetDefault("ldap_username_attribute", "uid")
	viper.SetDefault("ldap_name_attribute", "cn")
	viper.SetDefault("ldap_auto_create", false)
	viper.SetDefault("ldap_default_active", true)
	viper.SetDefault("ldap_timeout_seconds", 10)

	viper.SetDefault("oidc_enabled", false)
	viper.SetDefault("oidc_name", "Single sign-on")
	viper.SetDefault("oidc_scopes", "openid profile email")
	viper.SetDefault("oidc_username_claim", "preferred_username")
	viper.SetDefault("oidc_name_claim", "name")
	viper.SetDefault("oidc_groups_claim", "groups")
	viper.SetDefault("oidc_auto_create", false)
	viper.SetDefault("oidc_default_active", true)
	viper.SetDefault("oidc_auto_redirect", false)
	viper.SetDefault("oidc_button_text", "")
	viper.SetDefault("oidc_button_image", "")

	viper.SetDefault("auth_proxy_enabled", false)
	viper.SetDefault("auth_proxy_header", "Remote-User")
	viper.SetDefault("auth_proxy_name_header", "Remote-Name")
	viper.SetDefault("auth_proxy_groups_header", "Remote-Groups")
	viper.SetDefault("auth_proxy_auto_create", true)
	viper.SetDefault("auth_proxy_default_active", true)

	for _, envVar := range []string{
		"bind",
		"web_root",
		"jwt_encryption_key",
		"jwt_encryption_key_file",
		"logging",
		"offline",
		"compress",
		"swagger_enabled",
		"debug",
		"database_driver",
		"dsn",
		"dsn_file",
		"registration_disabled",
		"socials_disabled",
		"auto_import_enabled",
		"login_custom_text",
		"local_login_disabled",
		"worker_delay_seconds",
		"ldap_enabled",
		"ldap_url",
		"ldap_start_tls",
		"ldap_insecure_skip_verify",
		"ldap_ca_file",
		"ldap_bind_dn",
		"ldap_bind_password",
		"ldap_bind_password_file",
		"ldap_user_dn",
		"ldap_base_dn",
		"ldap_user_filter",
		"ldap_username_attribute",
		"ldap_name_attribute",
		"ldap_required_group",
		"ldap_admin_group",
		"ldap_auto_create",
		"ldap_default_active",
		"ldap_timeout_seconds",
		"oidc_enabled",
		"oidc_name",
		"oidc_issuer",
		"oidc_client_id",
		"oidc_client_secret",
		"oidc_client_secret_file",
		"oidc_scopes",
		"oidc_redirect_url",
		"oidc_username_claim",
		"oidc_name_claim",
		"oidc_groups_claim",
		"oidc_required_group",
		"oidc_admin_group",
		"oidc_auto_create",
		"oidc_default_active",
		"oidc_logout_url",
		"oidc_auto_redirect",
		"oidc_button_text",
		"oidc_button_image",
		"auth_proxy_enabled",
		"auth_proxy_header",
		"auth_proxy_name_header",
		"auth_proxy_groups_header",
		"auth_proxy_trusted_proxies",
		"auth_proxy_required_group",
		"auth_proxy_admin_group",
		"auth_proxy_auto_create",
		"auth_proxy_default_active",
		"auth_proxy_logout_url",
	} {
		if err := viper.BindEnv(envVar); err != nil {
			return err
		}
	}

	if err := viper.ReadInConfig(); err != nil { // Handle errors reading the config file
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return err
		}
	}

	if err := viper.Unmarshal(&a.Config); err != nil {
		return err
	}

	// Only non-default values from the configuration file or environment take
	// precedence over the database, so only those are marked as overridden.
	a.Config.Overrides = database.ConfigOverrides{
		RegistrationDisabled: a.Config.RegistrationDisabled && isConfigOverridden("registration_disabled"),
		SocialsDisabled:      a.Config.SocialsDisabled && isConfigOverridden("socials_disabled"),
		AutoImportEnabled:    a.Config.AutoImportEnabled && isConfigOverridden("auto_import_enabled"),
		LoginCustomText:      a.Config.LoginCustomText != "" && isConfigOverridden("login_custom_text"),
	}

	return nil
}

// isConfigOverridden reports whether a setting is explicitly set in the
// configuration file or through an environment variable.
func isConfigOverridden(key string) bool {
	if viper.InConfig(key) {
		return true
	}

	_, ok := os.LookupEnv("WT_" + strings.ToUpper(key))

	return ok
}

func (a *App) ResetConfiguration() error {
	if err := a.ReadConfiguration(); err != nil {
		return err
	}

	return a.Config.UpdateFromDatabase(a.db)
}

func (a *App) SetDSN() {
	if a.Config.DSN != "" {
		return
	}

	if a.Config.DSNFile == "" {
		return
	}

	a.logger.Info("reading DSNFile", "file", a.Config.DSNFile)

	dsn, err := os.ReadFile(a.Config.DSNFile)
	if err != nil {
		a.logger.Error("could not read DSN file", "error", err)
		return
	}

	a.Config.DSN = strings.TrimSpace(string(dsn))
}
