package quill

import "testing"

// TestHello verifies that Hello returns the classic greeting.
// Run just this test with: go test -run TestHello -v
func TestHello(t *testing.T) {
	got := Hello()
	want := "Hello, World!"
	if got != want {
		t.Errorf("Hello() = %q, want %q", got, want)
	}
}
