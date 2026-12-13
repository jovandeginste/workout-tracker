# Reverse-proxy authentication (Authelia + Traefik)

Trust an authenticating reverse proxy such as Authelia behind Traefik.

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

[Back to the README](../README.md)
