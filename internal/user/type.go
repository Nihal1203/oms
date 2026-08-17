package user

import "errors"

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrEmailAlreadyExists = errors.New("user with this email already exists")
	ErrInvalidCredentials = errors.New("incorrect email or password")
	ErrUnauthenticated    = errors.New("unauthenticated user")
)

type (
	User struct {
		ID        int64   `json:"id,omitempty"`
		FirstName string  `json:"firstName,omitempty"`
		LastName  *string `json:"lastName,omitempty"`
		Password  string  `json:"password,omitempty"`
		Email     string  `json:"email,omitempty"`
	}

	UserCreateResponse struct {
		Email  string `json:"email,omitempty"`
		Status string `json:"status,omitempty"`
	}

	UserLoginResponse struct {
		Token  string `json:"token,omitempty"`
		Status string `json:"status,omitempty"`
	}

	NewUser struct {
		FirstName string  `json:"firstName,omitempty"`
		LastName  *string `json:"lastName,omitempty"`
		Password  string  `json:"password,omitempty"`
		Email     string  `json:"email,omitempty"`
	}
)
