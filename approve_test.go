package mcpkit_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	mcpkit "github.com/bilus/mcp-kit"
)

func TestApprove_Refuses(t *testing.T) {
	cancel := func(context.Context, *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
		return &mcp.ElicitResult{Action: "cancel"}, nil
	}
	cases := []struct {
		name string
		ask  elicit
		want string
	}{
		{name: "a user who cancels", ask: cancel, want: `approval: the user answered cancel to "Allow change?`},
		{name: "a client without elicitation", ask: nil, want: "elicitation"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := module(t, args{"a.txt": poem})
			text, failed := call(t, connect(t, root, c.ask, mcpkit.Approve()), "change", args{"object": args{"file": "a.txt"}, "text": "x\n"})
			if !failed || !strings.Contains(text, c.want) {
				t.Errorf("got %q, failed %v; want %q", text, failed, c.want)
			}
			want(t, root, "a.txt", poem)
		})
	}
}

func TestApprove_QuestionDescribesEachChange(t *testing.T) {
	root := module(t, args{"a.txt": poem})
	asked := ""
	ask := func(_ context.Context, r *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
		asked = r.Params.Message
		return &mcp.ElicitResult{Action: "accept"}, nil
	}
	mustCall(t, connect(t, root, ask, mcpkit.Approve()), "change", args{"object": args{"file": "a.txt"}, "text": "x\n"})
	if want := "Allow change?\na.txt: 4 lines, now 1"; asked != want {
		t.Errorf("the question is %q, want %q", asked, want)
	}
}

func TestOperation_Confirm_AnswerCountsForTheSameChangesOnly(t *testing.T) {
	root := module(t, args{"a.txt": poem})
	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	if _, err := mcpkit.New(root, mcpkit.Approve()).Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	// This client repeats its calls by hand, to change the file in between.
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, &mcp.ClientOptions{MultiRoundTrip: &mcp.MultiRoundTripOptions{Disabled: true}})
	cs, err := client.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	params := &mcp.CallToolParams{Name: "change", Arguments: args{"object": args{"file": "a.txt", "match": "one"}, "text": "1"}}
	first, err := cs.CallTool(ctx, params)
	if err != nil || !first.NeedsInput() || len(first.InputRequests) != 1 {
		t.Fatalf("the first call returned %+v (error %v), want one question", first, err)
	}
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	params.InputResponses = mcp.InputResponseMap{}
	for id := range first.InputRequests {
		params.InputResponses[id] = &mcp.ElicitResult{Action: "accept"}
	}
	second, err := cs.CallTool(ctx, params)
	if err != nil || !second.NeedsInput() {
		t.Fatalf("the call with an answer for the old content returned %+v (error %v), want a new question", second, err)
	}
	want(t, root, "a.txt", "one\n")
}
