# mcp-kit

A Go library and a command that serve file actions over MCP. Every action
passes through hooks, which can refuse it, ask the user, log it or record it.

## The command

```sh
go install github.com/bilus/mcp-kit/cmd/mcp-kit@latest
mcp-kit -root /path/to/project -journal /path/to/journal.jsonl -approve
```

| Flag | Meaning |
| --- | --- |
| `-root` | Directory that the actions' paths are relative to. Default: the working directory. |
| `-journal` | File that gets one JSON line per applied operation, with each file's edits: the offsets, the removed text and the inserted text. |
| `-approve` | Ask the user before each operation. |

The command logs one line per operation to stderr.

For Claude Code, from the project's directory:

```sh
claude mcp add files -- mcp-kit -root . -journal .mcp-kit-journal.jsonl
```

## The tools

`change` replaces an object with text, `delete` removes an object, and
`insert` adds whole lines at a position. `copy` inserts a copy of an object
at a position, and `move` also takes the object out of its source.
`substitute` replaces each match of a regular expression in the files that
a glob matches. `batch` applies several actions as one operation.

```json
{"object": {"file": "main.go", "match": "oldName"}, "text": "newName"}
{"object": {"file": "main.go", "from": "func old(", "to": "\n}\n"}}
{"at": {"file": "main.go", "after": "import ("}, "text": "\t\"fmt\""}
{"object": {"file": "main.go", "from": "func help(", "to": "\n}\n"}, "to": {"file": "help.go", "at": "end"}}
{"object": {"file": "old.go"}, "to": {"file": "new.go"}}
{"object": {"file": "*.go"}, "pattern": "oldName\\((\\w+)\\)", "replacement": "newName(ctx, $1)"}
{"actions": [{"action": "delete", "object": {"file": "a.go", "match": "old\n"}}, {"action": "insert", "at": {"file": "a.go", "at": "end"}, "text": "new"}]}
```

| Object | Selects |
| --- | --- |
| `{"file": "a.go"}` | The whole file. `change` creates a missing file, and `delete` removes the file. |
| `{"file": "a.go", "match": "text"}` | That exact text, which must occur once. |
| `{"file": "a.go", "match": "text", "expect": 3}` | That exact text, which must occur 3 times. |
| `{"file": "a.go", "pattern": "re", "expect": 3}` | Each match of the regular expression, which must match 3 times, or once without `expect`. |
| `{"file": "a.go", "from": "text", "to": "text"}` | Whole lines: from the line that contains `from`, which must occur once, through the line of the first `to` after it. A text may hold line ends: `"\n}\n"` matches a line that holds a closing brace alone. |

| Position | Place |
| --- | --- |
| `{"file": "a.go", "before": "text"}` | Before the line that contains the text, which must occur once. |
| `{"file": "a.go", "after": "text"}` | After that line. |
| `{"file": "a.go", "at": "start"}`, `{"file": "a.go", "at": "end"}` | The file's first or last place. |

`copy` and `move` take one object: a file, one match, or a range. Their
destination `to` is a position, or a file's path alone:

- At a position, the object's text goes on lines of its own.
- A path alone must name no existing file. The server creates the file from
  the object, so `move` of a file object to a path renames the file.

An operation that changes two files changes both or none: when the second
write fails, the server puts the first file back.

A pattern has Go's syntax. It matches inside one line and never a line
end, as in sed, so `^` and `$` name the start and the end of each line.

`substitute` takes a file object whose path may be a glob, such as `*.go`
or `cmd/*/main.go`; `*` stays inside one directory. In the replacement,
`$1` or `${1}` stands for the first group and `$$` for a dollar sign. The
files must hold a match, and `expect` names the total of all files. A file
without a match is no part of the operation.

An entry of a `batch` holds a tool's name as `action`, beside that tool's
arguments. The server resolves the actions in their order, and each one
finds the files as the actions before it leave them. When one action does
not resolve, or a hook refuses, no file changes. The hooks get one
operation, with one change for each file. A batch that removes a file
cannot create a file below that file's path.

The server runs one operation at a time, from its first read to its last
hook. A hook must not call a tool of the same server: that call would wait
for the operation that the hook belongs to.

`insert` adds a line end to a text that lacks one.
It needs an existing file; `change` with a file object creates one.

A match that occurs another number of times is an error, and no file changes.

## The library

```go
server := mcpkit.New(root, mcpkit.Log(logger), readOnly{}, mcpkit.Approve())
err := server.Run(ctx, &mcp.StdioTransport{})
```

A hook sees each operation before any file is written:

```go
type readOnly struct{}

func (readOnly) Before(_ context.Context, op mcpkit.Operation) error {
	for _, c := range op.Changes {
		if strings.HasPrefix(c.Path, "vendor/") {
			return fmt.Errorf("%s is read-only", c.Path)
		}
	}
	return nil
}

func (readOnly) After(context.Context, mcpkit.Operation, error) {}
```

- `Before` gets the operation: its action and, per file, a `Change`. An
  error refuses the operation, and the client gets its text.
- A `Change` holds the old content as an `*io.SectionReader` and the edits
  as offsets with texts. `Change.New()` returns a reader of the new content.
  The server holds no whole content in memory, so a hook that reads one
  decides its own memory use. The readers work until `After` returns.
- `After` gets the outcome of every action, also of a refused or failed one.
- `op.Confirm(question)` asks the user a yes or no question. The server
  returns the question to the client, and the client repeats its call with
  the answer, so `Before` runs twice. An answer counts only for the same
  changes.

Hooks run in the order given to `New`. The built-in hooks are `Log`,
`Record` and `Approve`.
