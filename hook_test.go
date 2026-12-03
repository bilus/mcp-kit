package mcpkit_test

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	mcpkit "github.com/bilus/mcp-kit"
)

// named returns a hook that appends its calls to the trace.
func named(name string, trace *[]string, refuse error) *spy {
	s := &spy{before: func(mcpkit.Operation) error {
		*trace = append(*trace, name+" before")
		return refuse
	}}
	s.after = func(err error) { *trace = append(*trace, name+" after") }
	return s
}

func TestHook_RunInOrderOfRegistration(t *testing.T) {
	root := module(t, args{"a.txt": poem})
	var trace []string
	cs := connect(t, root, nil, named("first", &trace, nil), named("second", &trace, nil))
	mustCall(t, cs, "change", args{"object": args{"file": "a.txt"}, "text": "x\n"})
	want := []string{"first before", "second before", "first after", "second after"}
	if !reflect.DeepEqual(trace, want) {
		t.Errorf("the hooks ran as %v, want %v", trace, want)
	}
}

func TestHook_BeforeStopsAtTheFirstRefusal(t *testing.T) {
	root := module(t, args{"a.txt": poem})
	var trace []string
	cs := connect(t, root, nil, named("first", &trace, errors.New("no")), named("second", &trace, nil))
	if _, failed := call(t, cs, "change", args{"object": args{"file": "a.txt"}, "text": "x\n"}); !failed {
		t.Error("the refused call succeeded")
	}
	want := []string{"first before", "first after", "second after"}
	if !reflect.DeepEqual(trace, want) {
		t.Errorf("the hooks ran as %v, want %v", trace, want)
	}
}

func TestHook_LearnsOfAFailedWrite(t *testing.T) {
	root := module(t, args{})
	// No file can be created in a directory without the write permission.
	if err := os.Chmod(root, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(root, 0o755) })
	h := &spy{}
	text, failed := call(t, connect(t, root, nil, h), "change", args{"object": args{"file": "new.txt"}, "text": "x\n"})
	if !failed || !strings.Contains(text, "write new.txt: permission denied") {
		t.Errorf("got %q, failed %v; want the write's error", text, failed)
	}
	if h.befores != 1 || len(h.outcomes) != 1 || h.outcomes[0] == nil {
		t.Errorf("Before ran %d times and After got %v; want one call each, with the error", h.befores, h.outcomes)
	}
}
