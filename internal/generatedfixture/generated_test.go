package nexssflow

import (
	"context"
	"errors"
	"testing"

	"github.com/nexssp/flow/compiler"
	"github.com/nexssp/kernel/action"
	"github.com/nexssp/kernel/xerr"

	"github.com/nexssp/flowgen/internal/errsource"
	"github.com/nexssp/flowgen/internal/fixturelib"
)

func TestGeneratedBundleMetadataAndActions(t *testing.T) {
	bundle := Bundle(nil)
	if bundle.ID != "catalog" {
		t.Fatalf("bundle ID = %q, want catalog", bundle.ID)
	}
	if len(bundle.Libraries) != 1 || bundle.Libraries[0].Name != "catalog" {
		t.Fatalf("bundle libraries = %#v, want one catalog library", bundle.Libraries)
	}
	library := bundle.Libraries[0]
	if len(library.Actions) != 5 {
		t.Fatalf("action count = %d, want 5", len(library.Actions))
	}
	wantNames := []string{
		"catalog.echo",
		"catalog.echo_context",
		"catalog.find_user",
		"catalog.imported_failure",
		"catalog.lookup",
	}
	for i, action := range library.Actions {
		meta := action.Describe()
		if meta == nil || meta.Name != wantNames[i] {
			t.Fatalf("action[%d] metadata = %#v, want name %q", i, meta, wantNames[i])
		}
	}
	if got := actionByName(t, library.Actions, "catalog.find_user").Describe().Description; got != "Find a user by ID" {
		t.Fatalf("FindUser description = %q, want manifest description", got)
	}

	response, err := actionByName(t, library.Actions, "catalog.echo").DoAny(context.Background(), fixturelib.Request{ID: "alpha"})
	if err != nil {
		t.Fatalf("Echo DoAny() error = %v", err)
	}
	echoResponse, ok := response.(fixturelib.Response)
	if !ok {
		t.Fatalf("Echo response type = %T, want fixturelib.Response", response)
	}
	if got := echoResponse.Name; got != "alpha" {
		t.Fatalf("Echo response = %q, want alpha", got)
	}
}

func TestGeneratedActionFragmentComposesIntoExistingBundle(t *testing.T) {
	bundle := Bundle(nil)
	existingCount := len(bundle.Libraries[0].Actions)
	bundle.Libraries[0].Actions = append(bundle.Libraries[0].Actions, GenlibExtraActions()...)
	if err := compiler.ValidateBundle(bundle); err != nil {
		t.Fatalf("composed bundle is invalid: %v", err)
	}
	if got := len(bundle.Libraries[0].Actions); got != existingCount+1 {
		t.Fatalf("composed action count = %d, want %d", got, existingCount+1)
	}
	fragmentAction := actionByName(t, bundle.Libraries[0].Actions, "extra.lookup")
	response, err := fragmentAction.DoAny(context.Background(), fixturelib.Request{ID: "composed"})
	if err != nil {
		t.Fatalf("fragment action DoAny() error = %v", err)
	}
	fragmentResponse, ok := response.(fixturelib.Response)
	if !ok {
		t.Fatalf("fragment action response type = %T, want fixturelib.Response", response)
	}
	if got := fragmentResponse.Name; got != "composed" {
		t.Fatalf("fragment action response = %q, want composed", got)
	}
	if _, err := fragmentAction.DoAny(context.Background(), fixturelib.Request{ID: "missing"}); xerr.KindFrom(err) != xerr.KindInternal || !errors.Is(err, fixturelib.ErrUserNotFound) {
		t.Fatalf("fragment action error = %v, want Internal with original cause", err)
	}
}

func TestGeneratedContextAndErrorBehavior(t *testing.T) {
	actions := Bundle(nil).Libraries[0].Actions
	ctx := fixturelib.ScopeKey.With(context.Background(), "tenant-a")

	response, err := actionByName(t, actions, "catalog.echo_context").DoAny(ctx, fixturelib.Request{ID: "echo"})
	if err != nil {
		t.Fatalf("EchoContext DoAny() error = %v", err)
	}
	echoContextResponse, ok := response.(fixturelib.Response)
	if !ok {
		t.Fatalf("EchoContext response type = %T, want fixturelib.Response", response)
	}
	if got := echoContextResponse.Name; got != "echo/tenant-a" {
		t.Fatalf("EchoContext response = %q, want context value", got)
	}

	findUser := actionByName(t, actions, "catalog.find_user")
	response, err = findUser.DoAny(ctx, fixturelib.Request{ID: "u-123"})
	if err != nil {
		t.Fatalf("FindUser DoAny() error = %v", err)
	}
	findUserResponse, ok := response.(fixturelib.Response)
	if !ok {
		t.Fatalf("FindUser response type = %T, want fixturelib.Response", response)
	}
	if got := findUserResponse.Name; got != "u-123/tenant-a" {
		t.Fatalf("FindUser response = %q, want context value to pass through", got)
	}

	_, err = findUser.DoAny(ctx, fixturelib.Request{ID: "missing"})
	if xerr.KindFrom(err) != xerr.KindNotFound || !errors.Is(err, fixturelib.ErrUserNotFound) {
		t.Fatalf("mapped missing error = %v, want NotFound with original cause", err)
	}
	var appError *xerr.AppError
	if !errors.As(err, &appError) || appError.Message != "User not found" {
		t.Fatalf("mapped missing AppError = %#v, want safe message", appError)
	}

	_, err = findUser.DoAny(ctx, fixturelib.Request{ID: "invalid"})
	if xerr.KindFrom(err) != xerr.KindValidation {
		t.Fatalf("validation error kind = %q, want Validation", xerr.KindFrom(err))
	}
	if _, ok := errors.AsType[*fixturelib.ValidationError](err); !ok {
		t.Fatalf("mapped validation error does not preserve typed cause: %v", err)
	}

	_, err = findUser.DoAny(ctx, fixturelib.Request{ID: "app-error"})
	if xerr.KindFrom(err) != xerr.KindForbidden {
		t.Fatalf("existing AppError kind = %q, want preserved Forbidden", xerr.KindFrom(err))
	}

	canceled, cancel := context.WithCancel(ctx)
	cancel()
	_, err = findUser.DoAny(canceled, fixturelib.Request{ID: "u-456"})
	if xerr.KindFrom(err) != xerr.KindCanceled {
		t.Fatalf("canceled context kind = %q, want Canceled", xerr.KindFrom(err))
	}
}

func TestImportedErrorMappingsAndFallback(t *testing.T) {
	actions := Bundle(nil).Libraries[0].Actions
	importedFailure := actionByName(t, actions, "catalog.imported_failure")

	_, err := importedFailure.DoAny(context.Background(), fixturelib.Request{ID: "sentinel"})
	if xerr.KindFrom(err) != xerr.KindUnavailable || !errors.Is(err, errsource.ErrDependency) {
		t.Fatalf("sentinel mapping = %v, want Unavailable with imported sentinel cause", err)
	}

	_, err = importedFailure.DoAny(context.Background(), fixturelib.Request{ID: "typed"})
	if xerr.KindFrom(err) != xerr.KindDatabase {
		t.Fatalf("typed imported error kind = %q, want Database", xerr.KindFrom(err))
	}
	if _, ok := errors.AsType[*errsource.DependencyError](err); !ok {
		t.Fatalf("typed imported error does not preserve its cause: %v", err)
	}

	lookup := actionByName(t, actions, "catalog.lookup")
	_, err = lookup.DoAny(context.Background(), fixturelib.Request{ID: "missing"})
	if xerr.KindFrom(err) != xerr.KindInternal || !errors.Is(err, fixturelib.ErrUserNotFound) {
		t.Fatalf("unmapped error = %v, want Internal with original cause", err)
	}
}

func actionByName(t *testing.T, actions []action.AnyAction, name string) action.AnyAction {
	t.Helper()
	for _, action := range actions {
		if meta := action.Describe(); meta != nil && meta.Name == name {
			return action
		}
	}
	t.Fatalf("action %q not found", name)
	return nil
}
