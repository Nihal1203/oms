package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/Nihal1203/oms/internal/eventing/events"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	s SqlcRepsitory
	r RedisRepository
	e EventPublisher
}

func NewUserService(sqlcService SqlcRepsitory, redisService RedisRepository, eventPublisher EventPublisher) Service {
	return &UserService{s: sqlcService, r: redisService, e: eventPublisher}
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

	userID, err := u.s.CreateUser(ctx, newUser)
	if err != nil {
		return err
	}

	if u.e != nil {
		if err := u.e.Publish(ctx, events.EmailRequested{
			TemplateKey: "welcome_email",
			UserID:      userID,
			Email:       user.Email,
		}); err != nil {
			return fmt.Errorf("publish welcome email event: %w", err)
		}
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
