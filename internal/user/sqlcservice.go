package user

import (
	"context"
	"errors"
	"fmt"

	usersqlc "github.com/Nihal1203/oms/internal/user/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type UserSqlcService struct {
	queries *usersqlc.Queries
}

func NewUserSqlcService(queries *usersqlc.Queries) SqlcRepsitory {
	return &UserSqlcService{queries}

}

func (u *UserSqlcService) CreateUser(ctx context.Context, user NewUser) (int64, error) {
	return u.queries.CreateUser(ctx, usersqlc.CreateUserParams{
		Firstname: text(user.FirstName),
		Lastname:  optionalText(user.LastName),
		Password:  text(user.Password),
		Email:     text(user.Email),
	})
}

func (u *UserSqlcService) FindByEmail(ctx context.Context, email string) (*User, error) {
	row, err := u.queries.GetUserByEmail(ctx, text(email))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("query user by email: %w", err)
	}

	return &User{
		ID:        row.ID,
		FirstName: row.Firstname.String,
		LastName:  &row.Lastname.String,
		Password:  row.Password.String,
		Email:     row.Email.String,
	}, nil
}

func text(value string) pgtype.Text {
	return pgtype.Text{String: value, Valid: true}
}

func optionalText(value *string) pgtype.Text {
	if value == nil {
		return pgtype.Text{}
	}
	return text(*value)
}
