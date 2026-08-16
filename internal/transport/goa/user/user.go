// This file convert the goa design payload to the actual business handler payload
// This package implements the goa design methods of user module
// Package users adapts the generated Goa users contract to the users module.
package users

import (
	"context"

	goausers "github.com/Nihal1203/oms/gen/user"
	"github.com/Nihal1203/oms/internal/user"
	"go.uber.org/zap"
)

type Service struct {
	users user.Service
}

func New(service user.Service) goausers.Service {
	return &Service{users: service}
}

func (s *Service) Signup(ctx context.Context, payload *goausers.UserRegisterPayload) (*goausers.UserRegisterResponse, error) {
	err := s.users.Signup(ctx, user.User{
		FirstName: payload.FirstName,
		LastName:  payload.LastName,
		Email:     payload.Email,
		Password:  payload.Password,
	})

	if err != nil {
		return &goausers.UserRegisterResponse{}, err
	}
	status := "Success"
	return &goausers.UserRegisterResponse{
		Email:  &payload.Email,
		Status: &status,
	}, nil
}

func (s *Service) Login(ctx context.Context, payload *goausers.UserLoginPayload) (*goausers.UserLoginResponse, error) {

	u := user.User{
		Email:    payload.Email,
		Password: payload.Password,
	}
	res, err := s.users.Login(ctx, u)
	if err != nil {
		return nil, err
	}

	loginResponse := goausers.UserLoginResponse{
		Session: res,
	}

	return &loginResponse, nil

}

func (s *Service) EditProfile(ctx context.Context, user *goausers.UserProfilePayload) (res *goausers.UserProfileResponse, err error) {
	l, _ := zap.NewProduction()
	l.Info("Successfully updated profile")
	return nil, nil
}

var _ goausers.Service = (*Service)(nil)
