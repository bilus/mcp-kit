package mcpkit_test

import (
	"context"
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
