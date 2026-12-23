# Configuration

The configuration file, the environment variables and the settings you are most
likely to change.

The web server looks for a file `workout-tracker.yaml` (or `json` or `toml`) in
the current directory, or takes it's configuration from environment variables.
The most important variable is the JWT encryption key. If you don't provide it,
the key is randomly generated every time the server starts, invalidating all
current sessions.

Generate a secure key and write it to `workout-tracker.yaml`:

```bash
echo "jwt_encryption_key_file: ./jwt_encryption_key.txt" > ./workout-tracker.yaml
pwgen -c 32 > ./jwt_encryption_key.txt
```

or export it as an environment variable:

```bash
export WT_JWT_ENCRYPTION_KEY="$(pwgen -c 32)"
```

See `workout-tracker.example.yaml` for more options and details.

Other environment variables, with their default values:

```bash
WT_BIND="[::]:8080"
WT_WEB_ROOT="/my-workout-tracker"
WT_LOGGING="true"
WT_DEBUG="false"
WT_DATABASE_DRIVER="sqlite"
WT_DSN="./database.db"
WT_REGISTRATION_DISABLED="false"
WT_SOCIALS_DISABLED="false"
WT_AUTO_IMPORT_ENABLED="false"
WT_LOGIN_CUSTOM_TEXT=""
WT_DEV="false"
WT_WORKER_DELAY_SECONDS=60
WT_OFFLINE="false"
WT_SWAGGER_ENABLED="false"
```

> [!NOTE]  
> Setting `WT_OFFLINE` to `true` runs the app without making external geocoding
> requests (useful for offline environments or to avoid rate limits). In this
> mode, geocoding functions return nil results.

## Custom login text

You can show a custom message on the login page. The text is written in Markdown
and rendered to sanitized HTML. Set it in the admin interface under _Application
settings_, in `workout-tracker.yaml`:

```yaml
login_custom_text: |
  Welcome to this instance!

  Please contact the administrator for an account.
```

or with an environment variable:

```bash
export WT_LOGIN_CUSTOM_TEXT=$'**Welcome!**\n\nPlease contact the administrator.'
```

If set, values from the config file or environment take precedence over the
value stored through the admin interface. Such settings are disabled in the
admin interface, with a note explaining why.

## Local accounts

Local accounts are enabled by default. Set `local_login_disabled` (or
`WT_LOCAL_LOGIN_DISABLED`) to turn off password sign-in for them, for instance
when every user comes from a provider:

```yaml
local_login_disabled: true
```

What changes:

- The password form and the registration form disappear from the login page. The
  directory form stays when LDAP is enabled: that form signs in LDAP users, not
  just local ones.
- The sign-in and registration endpoints refuse the request as well, so hiding
  the form is not the only protection.
- Nothing else changes: accounts stay visible and editable under _Admin ->
  Users_ (including their authentication source and password), API keys keep
  working, and an existing session or API key stays valid until it expires.
- A warning is logged at start-up when local login is disabled and no other
  authentication method is configured, because then nobody can sign in.

Keep at least one account with a working authentication source before you turn
this on; otherwise you lock yourself out.

[Back to the README](../README.md)
