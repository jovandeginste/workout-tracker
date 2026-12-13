[![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/jovandeginste/workout-tracker)](https://github.com/jovandeginste/workout-tracker/blob/master/go.mod)
[![GitHub Release](https://img.shields.io/github/v/release/jovandeginste/workout-tracker)](https://github.com/jovandeginste/workout-tracker/releases/latest)
[![GitHub Downloads (all assets, latest release)](https://img.shields.io/github/downloads/jovandeginste/workout-tracker/latest/total)](https://github.com/jovandeginste/workout-tracker/releases/latest)

[![Go Report Card](https://goreportcard.com/badge/github.com/jovandeginste/workout-tracker)](https://goreportcard.com/report/github.com/jovandeginste/workout-tracker)
[![Libraries.io dependency status for GitHub repo](https://img.shields.io/librariesio/github/jovandeginste/workout-tracker)](https://libraries.io/go/github.com%2Fjovandeginste%2Fworkout-tracker%2Fv2)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Swagger Validator](https://img.shields.io/swagger/valid/3.0?specUrl=https%3A%2F%2Fraw.githubusercontent.com%2Fjovandeginste%2Fworkout-tracker%2Fmaster%2Fswagger%2Fswagger.json)](https://editor.swagger.io/?url=https://raw.githubusercontent.com/jovandeginste/workout-tracker/master/swagger/swagger.json)

[![Translation status](https://hosted.weblate.org/widget/workout-tracker/svg-badge.svg)](https://hosted.weblate.org/engage/workout-tracker/)

[![Chat on Matrix](https://matrix.to/img/matrix-badge.svg)](https://matrix.to/#/#workout-tracker:matrix.org)

> [!NOTE]  
> AI is used as a tool in this project. [Read more](#use-of-ai).

A workout tracking web application for personal use (or family, friends), geared
towards running and other GPX-based activities

Self-hosted, everything included.

Chat with the community
[on Matrix](https://matrix.to/#/#workout-tracker:matrix.org)

## Features

- upload workout records (gpx, tcx or fit files)
  - manually, or automatically via API (eg. Fitotrack)
- keep track of personal daily stats (weight, step count, ...)
  - manually, or via API and sync
- create manual workout records (weight lifting, push-ups, swimming, ...)
- create route segments to keep track of your progress
  - this application will try to detect matches of your workouts
  - detect common stretches in your own workouts and turn them into route
    segments
- keep track of equipment you are using
- check your progress through statistics
- see your "heatmap": where have you been (a lot)?

## :heart: Donate your workout files :heart:

We are collecting real workout files for testing purposes. If you want to
support the project, donate your files. You can open an issue and attach the
file, or send a pull request.

We are looking for general files from all sources, but also "raw" files from
devices. The first file type can be edited to remove personal information, but
the second type should be as pure (raw) as possible.

Make sure the file does not contain personally identifiable information,
specifically your home address! Preferably, share files from workouts that you
recorded while travelling.

Be sure to add some metadata in the issue or pull request, such as:

- the activity type (running, swimming, ...)
- the general location's name (city, national park, ...)
- anything relevant, such as whether there is heart rate or cadence data, or any
  other data

By donating the files, you grant the project full permission to use them as they
see fit.

## Getting started

### Docker

Run the latest image from GitHub Container Registry (latest and release images
are available for amd64 and arm64). The current directory is mounted as the data
directory.

```bash
# Latest master build
docker run -p 8080:8080 -v .:/data ghcr.io/jovandeginste/workout-tracker:latest

# Tagged release
docker run -p 8080:8080 -v .:/data ghcr.io/jovandeginste/workout-tracker:2.0.2
docker run -p 8080:8080 -v .:/data ghcr.io/jovandeginste/workout-tracker:2.0
docker run -p 8080:8080 -v .:/data ghcr.io/jovandeginste/workout-tracker:2

# Latest release
docker run -p 8080:8080 -v .:/data ghcr.io/jovandeginste/workout-tracker:release

# Run as non-root user; make sure . is owned by uid 1000
docker run -p 8080:8080 -v .:/data -u 1000:1000 ghcr.io/jovandeginste/workout-tracker
```

Open your browser at `http://localhost:8080`

To persist data and sessions, run:

```bash
docker run -p 8080:8080 \
    -e WT_JWT_ENCRYPTION_KEY=my-secret-key \
    -v $PWD/data:/data \
    ghcr.io/jovandeginste/workout-tracker:master
```

or read the JWT encryption key from a file:

```bash
docker run -p 8080:8080 \
    -e WT_JWT_ENCRYPTION_KEY_FILE=/run/secrets/jwt_encryption_key.txt \
    -v $PWD/jwt_encryption_key.txt:/run/secrets/jwt_encryption_key.txt \
    -v $PWD/data:/data \
    ghcr.io/jovandeginste/workout-tracker:master
```

or use docker compose

```bash
# Create directory that stores your data
mkdir -p /opt/workout-tracker
cd /opt/workout-tracker

# Download the base docker compose file
curl https://raw.githubusercontent.com/jovandeginste/workout-tracker/master/docker/docker-compose.base.yaml --output docker-compose.base.yaml

## For sqlite as database:
curl https://raw.githubusercontent.com/jovandeginste/workout-tracker/master/docker/docker-compose.sqlite.yaml --output docker-compose.yaml

## For postgres as database:
curl https://raw.githubusercontent.com/jovandeginste/workout-tracker/master/docker/docker-compose.postgres.yaml --output docker-compose.yaml
curl https://raw.githubusercontent.com/jovandeginste/workout-tracker/master/docker/postgres.env --output postgres.env

# Start the server
docker compose up -d
```

> **_NOTE:_** If using postgres, configure the parameters in `postgres.env`.

### Natively

Download a
[pre-built binary](https://github.com/jovandeginste/workout-tracker/releases) or
build it yourself (see [Development](#development) below).

Eg. for v2.0.2 on Linux x86_64:

```bash
wget https://github.com/jovandeginste/workout-tracker/releases/download/v2.0.2/workout-tracker-v2.0.2-linux-amd64.tar.gz
tar xf workout-tracker-v2.0.2-linux-amd64.tar.gz
./workout-tracker
```

To persist sessions, run:

```bash
export WT_JWT_ENCRYPTION_KEY=my-secret-key
./workout-tracker
```

or read the JWT encryption key from a file:

```bash
echo "my-secret-key" > ./jwt_encryption_key.txt
export WT_JWT_ENCRYPTION_KEY_FILE=./jwt_encryption_key.txt
./workout-tracker
```

This will create a new database file in the current directory and start the web
server at `http://localhost:8080`.

## Screenshots

### Login page

![](docs/login.png)

Login / registration form

- new users have to be activated by an admin
- registration can be disabled

### Dashboard

![](docs/dashboard.png)

Dashboard view with:

- personal totals
- running records
- a calendar view
- recent activities (by you and other users)

### Overview of workouts

![](docs/workout_overview.png)

Overview of all your activities, with summaries.

### Details of a single workout

![](docs/single_workout-dark.png)

Details of a workout, with:

- a zoomable, draggable map of the GPX track with more details per point
- many summarized statistics
- a breakdown per kilometer or per mile
- track color based on elevation of the segment
- graph of average speed and elevation per minute
- optional graph of heart rate, cadans

### Tooltips for even more information

![](docs/track.gif)

- green and red circle are start and end points of the track
- every point on the track has a tooltip with a summary at that moment
- hover over the breakdown per kilometer to highlight the point

### Upload your files

![](docs/upload_workouts.png)

- Upload one or multiple GPX files.
- Pick the type (running, cycling, ...) or let the application guess based on
  average speed.
- The files are parsed when uploaded: statistics and other information are
  calculated and stored in the database (serialized).
- Or add a workout manually.

![](docs/upload_workouts_manual.png)

### Statistics to follow your progress

![](docs/statistics.png)

- Graphs showing monthly aggregated statistics.
- Pick different time range or bucket size.

### Heatmap: where have you been?

![](docs/heatmap.png)

- Pan and zoom through over the map

### Daily measurements

![](docs/daily_overview.png)

- Keep track of your daily stats, like weight and steps.
- Used to calculate estimated calories burned during a workout.

### Basic multi-language support

![](docs/login-nl.png)

![](docs/profile.gif)

- Support for multiple languages (English, Dutch, German, Spanish, French,
  Italian, and many more)
- Switch between (supported) languages
  - Please help translate via
    [Weblate](https://hosted.weblate.org/projects/workout-tracker/web-interface/)
- Use the language configured in the browser (default)
- Re-calculate all previously uploaded workouts (useful while developing)

### Responsive design

![](docs/responsive.png)

- Usable on small and medium screens

### Light and dark mode

![](docs/single_workout-theme.jpg)

- Browser decides whether to use light or dark mode, based on your preferences

## Configuration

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

### Custom login text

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

After starting the server, you can access it at <http://localhost:8080> (the
default port). A login form is shown.

If no users are in the database (eg. when starting with an empty database), a
default `admin` user is created with password `admin`. You should change this
password in a production environment.

### Local accounts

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

### LDAP authentication

LDAP is optional and disabled by default. The app binds to the directory to
verify the password; directory passwords are never stored locally.

Auto-creation is off by default. Create the user first in _Admin -> Users -> New
user_ and select LDAP, or open an existing user and switch the authentication
pills to LDAP. A user with the LDAP source can only sign in through the
directory. A user with the local source keeps using the local password; an
existing local account is never linked to LDAP automatically. With auto-creation
off, a username that does not match an existing app account is rejected without
contacting the directory.

OpenLDAP example:

```yaml
ldap_enabled: true
ldap_url: ldaps://ldap.example.com:636
ldap_bind_dn: cn=workout-tracker,ou=services,dc=example,dc=com
ldap_bind_password_file: /run/secrets/ldap-bind-password
ldap_base_dn: ou=people,dc=example,dc=com
ldap_user_filter: "(uid={username})"
ldap_username_attribute: uid
ldap_name_attribute: cn
ldap_required_group: cn=workout-tracker-users,ou=groups,dc=example,dc=com
ldap_admin_group: cn=workout-tracker-admins,ou=groups,dc=example,dc=com
ldap_auto_create: false
```

Active Directory example:

```yaml
ldap_enabled: true
ldap_url: ldaps://dc01.example.com:636
ldap_bind_dn: CN=svc-workout,OU=Service Accounts,DC=example,DC=com
ldap_bind_password_file: /run/secrets/ldap-bind-password
ldap_base_dn: OU=Users,DC=example,DC=com
ldap_user_filter: "(sAMAccountName={username})"
ldap_username_attribute: sAMAccountName
ldap_name_attribute: displayName
ldap_admin_group: CN=Workout Admins,OU=Groups,DC=example,DC=com
ldap_auto_create: false
```

Instead of a service account, you can bind directly with a DN template:

```yaml
ldap_enabled: true
ldap_url: ldaps://ldap.example.com:636
ldap_user_dn: "uid={username},ou=people,dc=example,dc=com"
ldap_username_attribute: uid
ldap_name_attribute: cn
```

Group checks use the `memberOf` attribute. `ldap_required_group` restricts
access to members; `ldap_admin_group` makes members app admins on their next
login. Nested groups and group searches are not supported. In direct-bind mode,
the user must be able to read their own `memberOf` attribute.

Other settings: `ldap_start_tls` for StartTLS on `ldap://`, `ldap_ca_file` for a
private CA, `ldap_insecure_skip_verify` to skip certificate checks (not
recommended), `ldap_timeout_seconds` (default 10), and `ldap_auto_create`
(default false). All keys are also available as `WT_LDAP_*` environment
variables, e.g. `WT_LDAP_URL` and `WT_LDAP_BIND_PASSWORD_FILE`.

The app username is limited to 32 characters and must be a valid email address
or local part. Map `ldap_username_attribute` to a short attribute (`uid`,
`sAMAccountName`), not to a long `userPrincipalName`.

Security notes:

- Keep at least one local admin, so you can still sign in when the directory is
  unavailable.
- Set `registration_disabled: true`; otherwise someone can register a local
  account with the same username before the LDAP user first signs in.
- Disabling a user in LDAP stops new logins, but existing sessions and API keys
  remain valid until they expire or the app user is deactivated. Group changes
  are applied on the next login.
- There is currently no rate limiting on the login form. Direct binds can
  trigger account lockout policies in Active Directory.

### OpenID Connect (Authelia, Keycloak, ...)

Any provider with OpenID Connect discovery works: Authelia, Keycloak, Authentik,
Pocket ID, and so on. When enabled, the login page shows a "Log in with <name>"
button next to the local sign-in form. With `oidc_auto_redirect: true` visitors
are sent to the provider immediately instead.

Register an OAuth/OIDC client at the provider first. The redirect URI must be
`<web_root>/user/oauth/callback`, for example
`https://workout.example.com/user/oauth/callback`.

Authelia example:

```yaml
oidc_enabled: true
oidc_name: Authelia
oidc_issuer: https://auth.example.com
oidc_client_id: workout-tracker
oidc_client_secret_file: /run/secrets/oidc-client-secret
oidc_redirect_url: https://workout.example.com/user/oauth/callback
oidc_scopes: openid profile email groups
oidc_username_claim: preferred_username
oidc_name_claim: name
oidc_groups_claim: groups
oidc_required_group: workout-tracker-users
oidc_admin_group: workout-tracker-admins
oidc_auto_create: false
```

Keycloak example:

```yaml
oidc_enabled: true
oidc_name: Keycloak
oidc_issuer: https://keycloak.example.com/realms/home
oidc_client_id: workout-tracker
oidc_client_secret_file: /run/secrets/oidc-client-secret
oidc_redirect_url: https://workout.example.com/user/oauth/callback
oidc_scopes: openid profile email groups
oidc_username_claim: preferred_username
oidc_groups_claim: groups
oidc_admin_group: workout-tracker-admins
oidc_auto_create: false
```

- The authorization-code flow uses PKCE and verifies `state` and the ID-token
  `nonce` on the callback.
- `oidc_redirect_url` must exactly match the URI registered at the provider.
- Prefer `oidc_client_secret_file` over `oidc_client_secret`, so the secret is
  not in the configuration file.
- `oidc_username_claim` defaults to `preferred_username`, then falls back to
  `email` and `sub`. The app username must still be a valid email address or
  local part, at most 32 characters.
- `oidc_groups_claim` defaults to `groups`. Keycloak needs a group membership
  mapper that puts the groups in that claim.
- With `oidc_auto_create: false` (default), create the user first in _Admin ->
  Users -> New user_ and select OpenID Connect; the username must match the
  claim. Existing local accounts are never linked automatically.
- Set `oidc_auto_redirect: true` to skip the login form: visitors are sent to
  the provider straight away. If the flow cannot start, they land on the login
  page with `?manual=1` instead of looping between app and provider. Without
  `oidc_logout_url`, signing out sends them back in through the provider session
  right away.
- `oidc_button_text` replaces the entire button label, for example
  `Continue with SSO`; `oidc_name` is then only used as the fallback.
- `oidc_button_image` puts a logo on the button. It must be an absolute
  `http(s)` URL or a path under the web root, for example
  `/assets/provider.svg`. The image is served with the login page, so a local
  file has to be reachable there (a URL to the provider's logo is easiest).
- Group changes (including the admin group) are applied on the next login.
- Signing out clears the app session. Set `oidc_logout_url` (for example
  Keycloak's
  `https://keycloak.example.com/realms/home/protocol/openid-connect/logout`, or
  Authelia's `https://auth.example.com/logout`) to send the user to the
  provider's logout page; otherwise the provider session keeps you signed in.

#### The claims have to be in the ID token

The app reads the identity from the **ID token only** and never calls the
userinfo endpoint. A provider that sends `email`, `preferred_username` or
`groups` from userinfo alone completes the flow, but the login fails with
`invalid credentials` because the token carries no usable identity.

Authelia puts only the mandatory claims in the ID token unless a claims policy
says otherwise, and a claim also needs its scope allowed for the client:

```yaml
identity_providers:
  oidc:
    claims_policies:
      id_token_standard:
        id_token:
          - email
          - email_verified
          - name
          - preferred_username
          - groups
    clients:
      - client_id: workout-tracker
        claims_policy: id_token_standard
        scopes: [openid, profile, email, groups]
        redirect_uris:
          - https://workout.example.com/user/oauth/callback
```

Keycloak and Authentik call this a scope or a mapper; the point is the same. The
client authentication method can stay at the provider default: the app uses
standard OAuth2 client authentication, HTTP Basic first and form parameters as a
fallback.

Discovery is lazy. The configuration is read at start-up, but
`<oidc_issuer>/.well-known/openid-configuration` is only fetched on the first
login, with a 15 second timeout; a failure is cached for 30 seconds. The issuer
must be reachable from inside the container, so use its public HTTPS URL rather
than an internal service name.

#### Behind a forward-auth proxy

When a forward-auth middleware also fronts the app, the provider answers before
the app sees the request and its own login page becomes unreachable. With
`oidc_auto_redirect: true` the browser then bounces between app and provider.
Keep the login page, the assets and the API public:

```yaml
access_control:
  default_policy: deny
  rules:
    - domain: "workout.example.com"
      policy: bypass
      resources:
        - '^/user/signin(\?.*)?$'
        - "^/assets(/.*)?$"
        - "^/api(/.*)?$"
```

- The first matching rule wins, so this has to come before a broader wildcard
  rule.
- Resources are matched against the path _including_ the query string: without
  `(\?.*)?$` the pattern misses `/user/signin?manual=1`.
- Use single quotes in YAML; `\?` is an invalid escape in a double-quoted
  string.
- The API cannot stay behind the proxy either: an upload from FitoTrack or a
  script has no provider session, it sends an API key or token. Forward-auth
  would answer it with a login page instead of JSON. The app still requires its
  own credentials on `/api/v1`, so bypassing the path only moves the check back
  to the app.

#### Moving existing accounts to the provider

Lookup is strict, and deliberately so: usernames are compared case-sensitively,
an account is only accepted when its authentication source is OpenID Connect,
and a local account with the same name is never linked automatically. With
`oidc_auto_create: false` (the default) an unknown username is refused; with
`true` a new account is created, but a name that is already taken is still
refused instead of merged.

1. Pick the claim that matches the existing usernames:
   `oidc_username_claim: email` when the accounts are e-mail addresses,
   `preferred_username` for short names. Both claims have to be in the ID token.
2. Make the names match exactly, including case.
3. Switch each account under _Admin -> Users -> edit -> Authentication source_.
   New users can be created as OpenID Connect straight away.
4. Tell people that the local password of that account stops working; the
   provider's login, and its second factor, takes over.
5. Keep one local admin until the provider path is verified end to end.

API keys keep working; they are not tied to the authentication source.

#### When it does not work

| What you see                                            | What to check                                                                                        |
| ------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| Full round-trip, then `username or password incorrect`  | The ID token carries no usable claims: add the claims policy and the matching scopes.                |
| The log names a username, then refuses it               | The identity was read, but the app user is unknown, is local, or has another source.                 |
| The provider's login page at `/user/signin`             | Forward-auth intercepts the request: add the bypass rule.                                            |
| An API upload gets a login page or HTML instead of JSON | Forward-auth intercepts `/api/v1`: bypass it and let the app check the API key or token itself.      |
| `?manual=1` right away                                  | The flow could not start: check the logs and whether the issuer is reachable from the container.     |
| `invalid_client` or `invalid_request` at the provider   | `oidc_client_id` or `oidc_redirect_url` differs from the registration; it is compared byte for byte. |
| A long pause on the first login                         | Discovery timeout and retry cache; try again after half a minute.                                    |
| Signing out signs you straight back in                  | The provider session is still valid: set `oidc_logout_url`.                                          |

### Reverse-proxy authentication (Authelia + Traefik)

Authelia can also sit in front of the app as a Traefik forward-auth middleware.
It then authenticates the request and passes the identity in headers. The app
accepts those headers only from the proxy addresses in
`auth_proxy_trusted_proxies`.

```yaml
auth_proxy_enabled: true
auth_proxy_header: Remote-User
auth_proxy_name_header: Remote-Name
auth_proxy_groups_header: Remote-Groups
auth_proxy_trusted_proxies: 172.16.0.0/12,10.0.0.0/8
auth_proxy_required_group: workout-tracker-users
auth_proxy_admin_group: workout-tracker-admins
auth_proxy_auto_create: true
auth_proxy_default_active: true
auth_proxy_logout_url: https://auth.example.com/logout
```

Traefik labels for the app:

```yaml
traefik.http.middlewares.authelia.forwardauth.address: http://authelia:9091/api/verify?rd=https://auth.example.com
traefik.http.middlewares.authelia.forwardauth.authresponseheaders: Remote-User,Remote-Name,Remote-Groups
traefik.http.routers.workout-tracker.middlewares: authelia@docker
```

- The header names in the app configuration must match the `authresponseheaders`
  of the forward-auth middleware.
- Never expose the app directly to clients while proxy authentication is
  enabled; the header is only trustworthy when it comes from a listed proxy.
- **The proxy must strip incoming `Remote-*` (or configured) headers from
  clients** and only set them itself after authentication; the app trusts
  whatever a listed proxy sends.
- `Remote-User` must be a valid app username: an email address or its local
  part, at most 32 characters. Active Directory values like `DOMAIN\user` are
  rejected, so configure Authelia to send the plain username.
- Group names in `Remote-Groups` are matched exactly, including case.
- Set `auth_proxy_auto_create: false` and pre-create users when you want to
  control access; `true` creates a user on their first request.
- Signing out clears the app session, but Authelia keeps its own session, so the
  next request signs you in again. Set `auth_proxy_logout_url` to your
  provider's logout page (Authelia: `https://auth.example.com/logout`) so
  signing out ends the provider session too.

## API usage

The API is documented using
[swagger](https://editor.swagger.io/?url=https://raw.githubusercontent.com/jovandeginste/workout-tracker/master/swagger/swagger.yaml).
The app can also serve the Swagger UI itself: set `WT_SWAGGER_ENABLED=true` to
make it available at `/swagger/` (relative to the configured web root). You must
enable API access for your user, and copy the API key. You can use the API key
as a query parameter (`?api-key=${API_KEY}`) or as a header
(`Authorization: Bearer ${API_KEY}`).

You can configure some tools to automatically upload files to Workout Tracker,
using the `POST /api/v1/import/$program` API endpoint.

### Daily measurements

You can set or update a daily measurement record:

```bash
curl -sSL -H "Authorization: bearer your-api-key" \
  http://localhost:8080/api/v1/daily \
  --data @- <<EOF
{
  "date": "2025-01-13",
  "weight": 70,
  "weight_unit": "kg",
  "height": 178,
  "height_unit": "cm"
}
EOF
```

### Workouts

#### Manual creation

You can create a workout manually:

```bash
curl -sSL -H "Authorization: bearer your-api-key" \
  http://localhost:8080/api/v1/workouts \
  --data @- <<EOF
{
  "name": "Workout name",
  "date": "2025-02-03T10:26",
  "duration_hours": 1,
  "duration_minutes": 10,
  "distance": 13,
  "type": "running"
}
EOF
```

#### Update metadata

You can update the metadata of an existing workout without touching the recorded
GPS data. Only the fields you send are changed. The supported fields are the
same as for manual creation.

```bash
curl -sSL -X PATCH -H "Authorization: bearer your-api-key" \
  http://localhost:8080/api/v1/workouts/1 \
  --data @- <<EOF
{
  "type": "running",
  "notes": "Treadmill run"
}
EOF
```

#### Delete

```bash
curl -sSL -X DELETE -H "Authorization: bearer your-api-key" \
  http://localhost:8080/api/v1/workouts/1
```

#### Generic upload of a file

The generic upload endpoint takes the recording as body. Prepend the path with
`@` to tell `curl` to read the data from a file:

If you are uploading a GPX file (default):

```bash
curl -sSL -H "Authorization: bearer your-api-key" \
  http://localhost:8080/api/v1/import/generic \
  --data @path/to/recorded.gpx
```

If you upload FIT files or other file types, including GPX, include a query
parameter `name`:

```bash
curl -sSL -H "Authorization: bearer your-api-key" \
  http://localhost:8080/api/v1/import/generic?name=recorded.fit \
  --data @path/to/recorded.fit
```

#### FitoTrack automatic GPX export

Read
[their documentation](https://codeberg.org/jannis/FitoTrack/wiki/Auto-Export)
before you continue.

The path to POST to is: `/api/v1/import/fitotrack?api-key=${API_KEY}`

## Development

### Dev Container

#### Usage

This project contains a
[pre-built development container](https://containers.dev/guide/prebuild)
`ghcr.io/jovandeginste/workout-tracker-dev-container:latest` (see
`.devcontainer/devcontainer.json`). Inside the container, just run
`make build-server serve`. After building the project when running it, the app
port will be exposed automatically and you can access the app locally on your
machine via http://localhost:8080/.

#### Build

For building the dev container locally, the variables `GO_VERSION` and
`NODE_VERSION` must be set. Afterwards, the dev container can be built using the
[Dev Container CLI](https://github.com/devcontainers/cli/) via
`devcontainer build --workspace-folder ./.devcontainer-template/ --image-name ghcr.io/jovandeginste/workout-tracker-dev-container`.
Here's a full example using PowerShell:

```powershell
$env:GO_VERSION="1.24.1"
$env:NODE_VERSION="22"
devcontainer build --workspace-folder ./.devcontainer-template/ --image-name ghcr.io/jovandeginste/workout-tracker-dev-container
```

### Build and run it yourself

- install go
- clone the repository

```bash
go mod vendor
go build -o workout-tracker ./cmd/workout-tracker/
./workout-tracker
```

This does not require npm or Tailwind, since the compiled css is included in the
repository.

### Do some development

You need to install Golang and npm.

Alternatively, if you use [Nix](https://nixos.org/), you can use the provided
flake:

```bash
nix develop
# or with direnv
direnv allow
```

Because I keep forgetting how to build every component, I created a Makefile.

```bash
# Make everything. This is also the default target.
make all # Run tests and build all components

# Install Javascript libraries
make install-deps

# Testing
make test # Runs all the tests
make test-assets test-go # Run tests for the individual components

# Building
make build # Builds all components
make build-frontend # Builds the frontend assets
make build-templates # Builds the templ templates
make build-server # Builds the web server (includes build-templates)
make build-docker # Performs all builds inside Docker containers, creates a Docker image
make swagger # Generates swagger docs
make track-gif # Generates animated track demonstration (docs/track.gif)



# Running it
make serve # Runs the compiled binary

# Cleanin' up
make clean # Removes build artifacts

# Development
make dev-docker # Runs the server in a docker compose setup
make dev-docker-sqlite # Runs the server in a docker compose setup with SQLite
make dev-docker-clean # Removes volumes created by the dev-docker targets
make reset-testdata # Replaces data/database.db with known users, profiles and workouts
```

## Use of AI

AI is used for debugging, code writing, algorithm design and similar tasks. It
is a tool, not an author.

Every change in this project is either written by a human, or reviewed by a
human before it is merged. No code, documentation or translation ends up here
without a person checking it.

## What is this, technically?

A single binary that runs on any platform, with no dependencies.

The binary contains all assets to serve a web interface, through which you can
upload your GPX files, visualize your tracks and see their statistics and
graphs. The web application is multi-user, with a simple registration and
authentication form, session cookies and JWT tokens). New accounts are inactive
by default. An admin user can activate (or edit, delete) accounts. The default
database storage is a single SQLite file.

## What technologies are used

- Go, with some notable libraries
  - [gpxgo](github.com/tkrajina/gpxgo)
  - [Echo](https://echo.labstack.com/)
  - [Gorm](https://gorm.io)
  - [ctxi18n](https://github.com/invopop/ctxi18n)
  - [templ](https://templ.guide/)
  - [HTMX](https://htmx.org/)
- HTML, CSS and JS
  - [Lit](https://lit.dev/)
  - [Tailwind CSS](https://tailwindcss.com/)
  - [Iconify Design](https://iconify.design/)
  - [FullCalendar](https://fullcalendar.io/)
  - [Leaflet](https://leafletjs.com/)
  - [apexcharts](https://apexcharts.com/)
- Docker

The application uses OpenStreetMap and Esri as its map providers and for
geocoding a GPS coordinate to a location.

## Compatibility

This is a work in progress. If you find any problems, please let us know. The
application is tested with GPX files from these sources:

- Garmin Connect (export to GPX)
- FitoTrack (automatic export to GPX)
- Workoutdoors (export to GPX)
- Runtastic / Adidas Running using
  [this tool](https://github.com/Griffsano/RuntasticConverter)

## TODO

- write tests!!!!!
- add support for authentication through a reverse proxy
- add support for generic database drivers
  - added support for MySQL, but untested so far
  - added support for Postgres by @icewind1991
- add support for other types of import files (eg. Garmin fit files)
  - importing fit files works, kinda: there seems to be an issue with the
    elevation
  - see <https://github.com/tormoder/fit/issues/87>
  - <https://www.fitfileviewer.com/> gives the same elevation issue
