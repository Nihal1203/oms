package authenticate

import (
	"context"
	"errors"

	"github.com/redis/go-redis/v9"
)

type Authenticator struct {
	redisconn *redis.Client
}

func NewAuthenticator(conn *redis.Client) *Authenticator {
	return &Authenticator{redisconn: conn}
}

func (a *Authenticator) CheckIsValidUser(ctx context.Context, token string) (context.Context, error) {

	key := a.redisconn.Get(ctx, token)
	if key == nil {
		return nil, errors.New("User Not Authenticated")
	}

	ctx = context.WithValue(ctx, "token", key)
	return ctx, nil

}
