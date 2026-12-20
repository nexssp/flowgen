package fixturelib

import (
	"context"
	"errors"
	"fmt"

	"github.com/nexssp/kernel/xctx"
	"github.com/nexssp/kernel/xerr"

	catalog "github.com/nexssp/flowgen/internal/errsource"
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

var ScopeKey = xctx.NewKey[string]("nflowgen-fixture-scope")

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

func Greet(name string) string { return "hi " + name }

func Version() string { return "dev" }

func CurrentVersion() (string, error) { return "v0.1.0", nil }

func SplitScore(s string) (text string, length int) { return s, len(s) }

func Stats(s string) (characters, spaces int, err error) { return len(s), 0, nil }

func FixName(p *Request) *Response {
	if p == nil {
		return nil
	}
	return &Response{Name: p.ID}
}

//nolint:revive // intentionally places context.Context last to exercise trailing-context support.
func TrailingEcho(request Request, ctx context.Context) Response {
	if scope, ok := ScopeKey.From(ctx); ok {
		return Response{Name: request.ID + "/" + scope}
	}
	return Response{Name: request.ID}
}
