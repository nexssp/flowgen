package catalog

import (
	"context"
	"errors"
)

type FindUserRequest struct {
	ID string `json:"id"`
}

type User struct {
	Name string `json:"name"`
}

var ErrUserNotFound = errors.New("user not found")

// FindUser is the library function exposed as a typed Flow action.
func FindUser(ctx context.Context, request FindUserRequest) (User, error) {
	if err := ctx.Err(); err != nil {
		return User{}, err
	}
	if request.ID == "" || request.ID == "missing" {
		return User{}, ErrUserNotFound
	}
	return User{Name: request.ID}, nil
}
