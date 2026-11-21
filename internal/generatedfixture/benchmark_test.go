package nexssflow

import (
	"context"
	"testing"

	"github.com/nexssp/kernel/action"
	"github.com/nexssp/nflow-genlib/internal/fixturelib"
)

func BenchmarkActionWrapperComparison(b *testing.B) {
	var generated action.AnyAction
	for _, candidate := range Bundle(nil).Libraries[0].Actions {
		if candidate.Describe().Name == "catalog.echo" {
			generated = candidate
			break
		}
	}
	if generated == nil {
		b.Fatal("generated catalog.echo action not found")
	}
	handwritten := action.New[fixturelib.Request, fixturelib.Response]("catalog.echo", func(_ context.Context, request fixturelib.Request) (fixturelib.Response, error) {
		return fixturelib.Echo(request), nil
	}).Build()
	ctx := context.Background()
	request := fixturelib.Request{ID: "benchmark"}

	b.Run("generated", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, err := generated.DoAny(ctx, request); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("handwritten", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, err := handwritten.DoAny(ctx, request); err != nil {
				b.Fatal(err)
			}
		}
	})
}
