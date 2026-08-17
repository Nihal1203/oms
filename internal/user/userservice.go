package user

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	s SqlcRepsitory
	r RedisRepository
}

func NewUserService(sqlcService SqlcRepsitory, redisService RedisRepository) Service {
	return &UserService{s: sqlcService, r: redisService}
}

func (u *UserService) Signup(ctx context.Context, user User) error {

	_, err := u.s.FindByEmail(ctx, user.Email)
	switch {
	case err == nil:
		return ErrEmailAlreadyExists
	case !errors.Is(err, ErrUserNotFound):
		return fmt.Errorf("check whether user exists: %w", err)
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(user.Password), 10)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	newUser := NewUser{
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Password:  string(passwordHash),
		Email:     user.Email,
	}

	if err := u.s.CreateUser(ctx, newUser); err != nil {
		return err
	}

	return nil
}

func (u *UserService) Login(ctx context.Context, user User) (*string, error) {
	dbuser, err := u.s.FindByEmail(ctx, user.Email)

	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, ErrUserNotFound
		}

		return nil, fmt.Errorf("check whether user exists: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(dbuser.Password),
		[]byte(user.Password),
	); err != nil {
		return nil, err
	}

	session, err := u.r.CreateToken(ctx, dbuser.ID, dbuser.Email)
	if err != nil {
		return nil, err
	}

	return session, nil
}
