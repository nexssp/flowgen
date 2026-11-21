package fixturelib

import (
	"context"
	"errors"
	"fmt"

	"github.com/nexssp/kernel/xctx"
	"github.com/nexssp/kernel/xerr"
	catalog "github.com/nexssp/nflow-genlib/internal/errsource"
)

type Request struct {
	ID          string   `json:"id"`
	IgnoredData chan int `json:"-"`
}

type Response struct {
	Name string `json:"name"`
}

type ValidationError struct {
	Field string
}

func (err *ValidationError) Error() string {
	return "invalid field: " + err.Field
}

var ErrUserNotFound = errors.New("user not found")

var ScopeKey = xctx.NewKey[string]("nflow-genlib-fixture-scope")

func Echo(request Request) Response {
	return Response{Name: request.ID}
}

func Lookup(request Request) (Response, error) {
	if request.ID == "missing" {
		return Response{}, fmt.Errorf("lookup failed: %w", ErrUserNotFound)
	}
	if request.ID == "invalid" {
		return Response{}, &ValidationError{Field: "id"}
	}
	return Response{Name: request.ID}, nil
}

func EchoContext(ctx context.Context, request Request) Response {
	if scope, ok := ScopeKey.From(ctx); ok {
		return Response{Name: request.ID + "/" + scope}
	}
	return Response{Name: request.ID}
}

func FindUser(ctx context.Context, request Request) (Response, error) {
	if err := ctx.Err(); err != nil {
		return Response{}, err
	}
	if request.ID == "missing" {
		return Response{}, fmt.Errorf("lookup failed: %w", ErrUserNotFound)
	}
	if request.ID == "invalid" {
		return Response{}, &ValidationError{Field: "id"}
	}
	if request.ID == "app-error" {
		return Response{}, fmt.Errorf("existing app error: %w", xerr.Forbidden("access denied"))
	}
	scope, _ := ScopeKey.From(ctx)
	return Response{Name: request.ID + "/" + scope}, nil
}

func ImportedFailure(request Request) (Response, error) {
	if request.ID == "sentinel" {
		return Response{}, fmt.Errorf("wrapped dependency error: %w", catalog.ErrDependency)
	}
	return Response{}, &catalog.DependencyError{Code: request.ID}
}
