package safego

import (
	"errors"
	"strings"
	"testing"
)

func TestRecoverFuncConvertsPanicToError(t *testing.T) {
	var got error
	func() {
		defer RecoverFunc("test.worker", func(err error) {
			got = err
		})
		panic("boom")
	}()
	if got == nil {
		t.Fatal("expected panic error")
	}
	if !strings.Contains(got.Error(), "test.worker") || !strings.Contains(got.Error(), "boom") {
		t.Fatalf("unexpected panic error: %v", got)
	}
}

func TestRecoverFuncAllowsNormalReturn(t *testing.T) {
	expected := errors.New("should not be called")
	got := expected
	func() {
		defer RecoverFunc("test.worker", func(err error) {
			got = err
		})
		got = nil
	}()
	if got != nil {
		t.Fatalf("unexpected error: %v", got)
	}
}
