package authenticate

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/redis/go-redis/v9"
)

var ErrUnauthenticated = errors.New("unauthenticated")

type contextKey string

const SessionKey contextKey = "session"

type Authenticator struct {
	redisconn *redis.Client
}

func NewAuthenticator(conn *redis.Client) *Authenticator {
	return &Authenticator{redisconn: conn}
}

func (a *Authenticator) CheckIsValidUser(ctx context.Context, token string) (context.Context, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, ErrUnauthenticated
	}

	value, err := a.redisconn.Get(ctx, token).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, ErrUnauthenticated
		}
		return nil, err
	}

	var stored struct {
		UserID int64  `json:"userID"`
		Email  string `json:"email"`
	}
	if err := json.Unmarshal([]byte(value), &stored); err != nil || stored.UserID <= 0 || stored.Email == "" {
		return nil, ErrUnauthenticated
	}

	return context.WithValue(ctx, SessionKey, Session{Token: token, UserID: stored.UserID, Email: stored.Email}), nil
}

type Session struct {
	Token  string
	UserID int64
	Email  string
}

func SessionFromContext(ctx context.Context) (Session, bool) {
	session, ok := ctx.Value(SessionKey).(Session)
	return session, ok
}

func (a *Authenticator) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const prefix = "Bearer "
		header := r.Header.Get("Authorization")
		if len(header) <= len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
			http.Error(w, "authentication required", http.StatusUnauthorized)
			return
		}

		ctx, err := a.CheckIsValidUser(r.Context(), header[len(prefix):])
		if err != nil {
			if errors.Is(err, ErrUnauthenticated) {
				http.Error(w, "invalid or expired session", http.StatusUnauthorized)
				return
			}
			http.Error(w, "authentication service unavailable", http.StatusInternalServerError)
			return
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
