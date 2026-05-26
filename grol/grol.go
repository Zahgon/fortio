// Package grol interfaces with the GROL scripting engine.
package grol

import (
	"grol.io/grol/eval"
	"grol.io/grol/object"
)

// MapToStruct converts a grol map to a struct of type T by doing a JSON roundtrip.
func MapToStruct[T any](t *T, omap object.Map) error { _ = "STUB: not implemented"; return nil }

func createFortioGrolFunctions(state *eval.State, scriptInit string) error {
	_ = "STUB: not implemented"
	return nil
}

// Shorter alias for http load test; can't use "load" as that's grol built-in for loading files.
// Note we can't use eval.AddEvalResult() as we already made the state.

// Add a conversion from seconds to durations int.

// The above failure would be bug, thus the panic, while the below is a user error.

func grolLoad(env any, _ string, args []object.Object) object.Object {
	_ = "STUB: not implemented"
	return *new(object.Object)
}

// to JSON and then back to RunnerOptions

// Use http as the base/most common - it has everything we need and we can transfer the URL into
// Destination for other types.

// Restore terminal to normal mode while the runner runs so ^C is handled by the regular fortio aborter code.

// no timeout.

// re deserialize that one as grpc has unique options.

// Put it back to grol mode when done. alternative is have ro.Out = s.Out and carry cancel function to runner's.

// third place we do this or similar...

//nolint:gosec // we do want 644

// This is basically "unjson"'s implementation.

func grolCurl(env any, _ string, args []object.Object) object.Object {
	_ = "STUB: not implemented"
	return *new(object.Object)
}

// must be pre-sorted!

func ScriptMode(scriptInit string) int {
	_ = "STUB: not implemented"
	// we already have either 0 or exactly 1 argument from the flag parsing.
	return 0
}

// In interactive mode the state is created by that function, but there is a Hook so we use that so init script
// can also set state even in interactive mode.

// TODO: Carry some flags from the grol binary rather than hardcoded "safe"-ish config here.

// Maybe move some of the logic to grol package? (it's copied from grol's main for now)
