package safego

import (
	"fmt"
	"log/slog"
	"runtime/debug"
)

// Go starts fn in a goroutine and logs any panic instead of letting it crash the process.
func Go(name string, fn func()) {
	go func() {
		defer Recover(name)
		fn()
	}()
}

// Recover logs a panic with stack information. It is intended for goroutine entrypoints.
func Recover(name string) {
	if r := recover(); r != nil {
		slog.Error("goroutine.panic_recovered",
			"goroutine", name,
			"panic", r,
			"stack", string(debug.Stack()),
		)
	}
}

// RecoverFunc logs a panic and lets callers convert it into a domain error or event.
func RecoverFunc(name string, onPanic func(error)) {
	if r := recover(); r != nil {
		err := fmt.Errorf("goroutine %s panic: %v", name, r)
		slog.Error("goroutine.panic_recovered",
			"goroutine", name,
			"error", err,
			"stack", string(debug.Stack()),
		)
		if onPanic != nil {
			onPanic(err)
		}
	}
}
