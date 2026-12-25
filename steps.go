package quill

import (
	"context"
	"os"
	"strings"
	"sync"

	"github.com/varar-dev/varar/go/core"
	"github.com/varar-dev/varar/go/varar"
)

// Ctx is the step state shared by the oath step files. State is
// full-replacement: a stimulus returns the whole next Ctx.
type Ctx struct {
	// Dir is the temporary directory that holds the post under test.
	Dir string
	// Watch is the quill that keeps running while the example goes on.
	Watch *watch
}

// watch is a quill --watch running in the background of an example, and the
// temporary directory of the example. Not all examples use both.
type watch struct {
	ctx     context.Context
	stop    context.CancelFunc
	running sync.WaitGroup
	dir     string
	errOut  output
}

// makeDir creates the temporary directory, which Close removes.
func (w *watch) makeDir() (string, error) {
	dir, err := os.MkdirTemp("", "quill-oath-")
	w.dir = dir
	return dir, err
}

// Close stops quill, waits for it to end and removes the temporary directory.
func (w *watch) Close() error {
	w.stop()
	w.running.Wait()
	return os.RemoveAll(w.dir)
}

// output collects what quill prints in the background, while a step reads it.
type output struct {
	mutex sync.Mutex
	text  strings.Builder
}

func (o *output) Write(p []byte) (int, error) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	return o.text.Write(p)
}

func (o *output) String() string {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	return o.text.String()
}

// BuildRegistry threads one Steps builder through the register functions in
// oaths.steps.go. An oath can use the steps of all of them.
func BuildRegistry() core.Registry {
	s := varar.NewSteps[Ctx]()
	registerUsing(s)
	registerCli(s)
	return s.Registry()
}

// Context is the fresh initial state per step file. The watch is closed when the
// example ends, also when it fails.
func Context(_ string, run *varar.RunContext) (any, error) {
	ctx, stop := context.WithCancel(context.Background())
	return Ctx{Watch: varar.Use(run, &watch{ctx: ctx, stop: stop})}, nil
}
