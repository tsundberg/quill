package quill

import (
	"github.com/varar-dev/varar/go/core"
	"github.com/varar-dev/varar/go/varar"
)

// Ctx is the step state shared by the oath step files. State is
// full-replacement: a stimulus returns the whole next Ctx.
type Ctx struct {
	// Dir is the temporary directory that holds the post under test.
	Dir string
}

// BuildRegistry threads one Steps builder through every oath's register func.
// The worker adds one register function per oath (see oaths.steps.go).
func BuildRegistry() core.Registry {
	s := varar.NewSteps[Ctx]()
	registerUsing(s)
	registerIncludeSyntax(s)
	registerIncludeRendering(s)
	registerCaching(s)
	registerCli(s)
	return s.Registry()
}

// Context is the fresh initial state per step file.
func Context(file string) any {
	return Ctx{}
}
