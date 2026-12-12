package middleware

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

type ctxKey int

const (
	ctxKeyActor ctxKey = iota
	ctxKeyTenant
)

// Actor is the authenticated principal.
type Actor struct {
	ID       uuid.UUID
	TenantID uuid.UUID
	Roles    []string
}

func (a Actor) HasRole(role string) bool {
	for _, r := range a.Roles {
		if r == role {
			return true
		}
	}
	return false
}

type TokenValidator interface {
	Validate(ctx context.Context, bearer string) (Actor, error)
}

var ErrUnauthenticated = errors.New("unauthenticated")

func ActorFromContext(ctx context.Context) (Actor, bool) {
	a, ok := ctx.Value(ctxKeyActor).(Actor)
	return a, ok
}

func TenantFromContext(ctx context.Context) (uuid.UUID, bool) {
	t, ok := ctx.Value(ctxKeyTenant).(uuid.UUID)
	return t, ok
}

func withActor(ctx context.Context, a Actor) context.Context {
	ctx = context.WithValue(ctx, ctxKeyActor, a)
	ctx = context.WithValue(ctx, ctxKeyTenant, a.TenantID)
	return ctx
}

// Auth rejects requests without a valid bearer token. On success it injects
// the Actor and TenantID into the request context.
func Auth(v TokenValidator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			const prefix = "Bearer "
			if !strings.HasPrefix(h, prefix) {
				http.Error(w, "missing bearer token", http.StatusUnauthorized)
				return
			}
			token := strings.TrimPrefix(h, prefix)
			if len(token) == 0 {
				http.Error(w, "empty bearer token", http.StatusUnauthorized)
				return
			}
			actor, err := v.Validate(r.Context(), token)
			if err != nil {
				http.Error(w, "invalid token", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r.WithContext(withActor(r.Context(), actor)))
		})
	}
}

// StaticTokenValidator is a minimal validator for tests and local dev. It maps
// exact bearer strings to Actors. Production uses a federated validator.
type StaticTokenValidator struct {
	tokens map[string]Actor
}

func NewStaticTokenValidator(tokens map[string]Actor) *StaticTokenValidator {
	return &StaticTokenValidator{tokens: tokens}
}

func (v *StaticTokenValidator) Validate(_ context.Context, bearer string) (Actor, error) {
	for tok, actor := range v.tokens {
		if subtle.ConstantTimeCompare([]byte(tok), []byte(bearer)) == 1 {
			return actor, nil
		}
	}
	return Actor{}, ErrUnauthenticated
}

// RequireRole enforces that the authenticated actor holds role.
func RequireRole(role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			a, ok := ActorFromContext(r.Context())
			if !ok {
				http.Error(w, "unauthenticated", http.StatusUnauthorized)
				return
			}
			if !a.HasRole(role) {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
