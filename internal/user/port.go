package user

import "context"

type Service interface {
	Signup(ctx context.Context, user User) error
	Login(ctx context.Context, user User) (*string, error)
}

type SqlcRepsitory interface {
	CreateUser(ctx context.Context, user NewUser) error
	FindByEmail(ctx context.Context, email string) (*User, error)
}

type RedisRepository interface {
	CreateToken(ctx context.Context, email string) (*string, error)
}
