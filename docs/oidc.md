# OpenID Connect (Authelia, Keycloak, ...)

Let users sign in through an OpenID Connect provider.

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

### The claims have to be in the ID token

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

### Behind a forward-auth proxy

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

### Moving existing accounts to the provider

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

### When it does not work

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

[Back to the README](../README.md)
