package auth

import (
	"context"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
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

	group         singleflight.Group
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

func (l *OIDCLazy) cachedProvider() *OIDC {
	l.mu.RLock()
	defer l.mu.RUnlock()

	return l.provider
}

// recentFailure returns the last discovery error while the retry interval has
// not elapsed, so a down provider is not hit on every login attempt.
func (l *OIDCLazy) recentFailure() error {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if l.lastErr != nil && time.Since(l.lastErrAt) < l.retryInterval {
		return l.lastErr
	}

	return nil
}

// get returns the discovered provider. Concurrent callers share one discovery
// attempt, and a caller whose request is canceled stops waiting without
// aborting the shared attempt.
func (l *OIDCLazy) get(ctx context.Context) (*OIDC, error) {
	if provider := l.cachedProvider(); provider != nil {
		return provider, nil
	}

	if err := l.recentFailure(); err != nil {
		return nil, err
	}

	result := l.group.DoChan("discover", func() (any, error) {
		if provider := l.cachedProvider(); provider != nil {
			return provider, nil
		}

		if err := l.recentFailure(); err != nil {
			return nil, err
		}

		discoveryCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), defaultOIDCDiscoveryTimeout)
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
	})

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case res := <-result:
		if res.Err != nil {
			return nil, res.Err
		}

		return res.Val.(*OIDC), nil
	}
}

// LoginURL returns the provider URL the browser must visit to sign in.
func (l *OIDCLazy) LoginURL(ctx context.Context, state, nonce string) (string, error) {
	provider, err := l.get(ctx)
	if err != nil {
		return "", err
	}

	return provider.LoginURL(state, nonce), nil
}

// Exchange trades the authorization code for an identity.
func (l *OIDCLazy) Exchange(ctx context.Context, code, nonce string) (*Identity, error) {
	provider, err := l.get(ctx)
	if err != nil {
		return nil, err
	}

	return provider.Exchange(ctx, code, nonce)
}
