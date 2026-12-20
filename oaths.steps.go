package quill

import "github.com/varar-dev/varar/go/varar"

// Placeholder step bindings — one register function per oath, named after it.
// The worker replaces these with real stimuli and sensors that drive Run.
// Until then no oath example is bound and the oath suite runs zero examples.
//
// Binding note (verified in the Go port): cucumber {string} captures
// double-quoted cells, not backticked ones — the oaths' backticked directive
// cells need literal backticks in the pattern plus a parameter type that
// matches bare text, or custom parameter types.
func registerIncludeSyntax(s *varar.Steps[Ctx])    {}
func registerIncludeRendering(s *varar.Steps[Ctx]) {}
func registerCaching(s *varar.Steps[Ctx])          {}
func registerCli(s *varar.Steps[Ctx])              {}
