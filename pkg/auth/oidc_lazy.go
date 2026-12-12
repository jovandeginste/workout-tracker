package auth

import (
	"context"
	"sync"
	"time"
)

const (
	defaultOIDCDiscoveryTimeout = 15 * time.Second
	defaultOIDCDiscoveryRetry   = 30 * time.Second
)

// OIDCLazy is an OIDC authenticator that discovers the provider on first use
// and retries after a failure. Construction only checks the configuration; no
// network is needed.
type OIDCLazy struct {
	cfg OIDCConfig

	mu            sync.RWMutex
	provider      *OIDC
	lastErr       error
	lastErrAt     time.Time
	retryInterval time.Duration
}

// NewOIDCLazy validates the configuration and returns an OIDC authenticator
// whose provider discovery happens on first use.
func NewOIDCLazy(cfg OIDCConfig) (*OIDCLazy, error) {
	if err := validateOIDCConfig(cfg); err != nil {
		return nil, err
	}

	return &OIDCLazy{
		cfg:           normalizeOIDCConfig(cfg),
		retryInterval: defaultOIDCDiscoveryRetry,
	}, nil
}

// get returns the discovered provider, or discovers it now. A failure is
// cached for the retry interval, so a down provider is not hit on every login
// attempt.
func (l *OIDCLazy) get(ctx context.Context) (*OIDC, error) {
	l.mu.RLock()
	provider, lastErr, lastErrAt := l.provider, l.lastErr, l.lastErrAt
	l.mu.RUnlock()

	if provider != nil {
		return provider, nil
	}

	if lastErr != nil && time.Since(lastErrAt) < l.retryInterval {
		return nil, lastErr
	}

	discoveryCtx, cancel := context.WithTimeout(ctx, defaultOIDCDiscoveryTimeout)
	defer cancel()

	provider, err := NewOIDC(discoveryCtx, l.cfg)

	l.mu.Lock()
	defer l.mu.Unlock()

	if err != nil {
		l.lastErr = err
		l.lastErrAt = time.Now()

		return nil, err
	}

	l.provider = provider
	l.lastErr = nil

	return provider, nil
}

// LoginURL returns the provider URL the browser must visit to sign in.
func (l *OIDCLazy) LoginURL(ctx context.Context, state, nonce string) (string, string, error) {
	provider, err := l.get(ctx)
	if err != nil {
		return "", "", err
	}

	url, verifier := provider.LoginURL(state, nonce)

	return url, verifier, nil
}

// Exchange trades the authorization code for an identity.
func (l *OIDCLazy) Exchange(ctx context.Context, code, nonce, verifier string) (*Identity, error) {
	provider, err := l.get(ctx)
	if err != nil {
		return nil, err
	}

	return provider.Exchange(ctx, code, nonce, verifier)
}
