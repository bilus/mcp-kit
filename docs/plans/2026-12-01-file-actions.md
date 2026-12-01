# File actions over MCP with hooks

Requirement source: drafted
Codex pass: done 2026-12-01 (two passes, by `codex exec`, model gpt-6.2-sol)

## Requirement

The server is an MCP server built with the Go package `mcpkit`. A client is
an MCP client, such as Claude Code.

1. When a client calls `change` with an object and text, the server shall replace the object with that text.
2. When a client calls `delete` with an object, the server shall remove the object.
3. When a client calls `insert` with a position and text, the server shall insert the text at that position.
4. When a client calls `move` with an object and a destination, the server shall remove the object from its source and insert it at the destination.
5. When a client calls `copy` with an object and a destination, the server shall insert a copy of the object at the destination.
6. When a client calls `substitute` with a file object, a regular expression and a replacement, the server shall replace each match in every selected file, expanding `$1` to the first group.
7. If a match object finds another number of matches than its expected count, then the server shall return an error that names the number found and change no file.
8. When a client calls `batch` with a list of actions, the server shall apply all of them, or change no file when one of them does not resolve or a hook refuses.
9. When an action's objects have resolved, the server shall call `Before` of each hook with the operation before it changes a file.
10. If a hook's `Before` returns an error, then the server shall change no file and return that error's text to the client.
11. When an action is applied, refused or fails, the server shall call `After` of each hook with the outcome.
12. Where the Approve hook is registered, the server shall ask the user through the client, naming each path, and apply the operation only when the user accepts.
13. Where the Record hook is registered, the server shall append one JSON line per applied operation, with its action and each file's content before and after.
14. Where the Log hook is registered, the server shall log one record per operation, with its action, its paths and its outcome.

All 14 sentences are drafted.

## Vocabulary and semantics

- Action: what one tool call asks for. An entry of a `batch` is an action too.

  | Tool | Arguments |
  | --- | --- |
  | `change` | `object`, `text` |
  | `delete` | `object` |
  | `insert` | `at` (a position), `text` |
  | `move`, `copy` | `object`, `to` (a destination) |
  | `substitute` | `object` (a file object), `pattern`, `replacement`, `expect` (optional, the total of matches) |
  | `batch` | `actions`: a list of entries, each `{"action": "delete", ...}` with that tool's arguments |

- Object: what an action selects.

  | Object | JSON | Selects |
  | --- | --- | --- |
  | file | `{"file": "a.go"}` | the whole file; for `substitute`, `file` may be a glob such as `*.go` |
  | match | `{"file": "a.go", "match": "text", "expect": 1}` | that exact text; `expect` defaults to 1 |
  | pattern | `{"file": "a.go", "pattern": "re", "expect": 1}` | each match of the regular expression |
  | range | `{"file": "a.go", "from": "text", "to": "text"}` | whole lines, from the line that contains `from` through the next line that contains `to` |
  | lines | `{"file": "a.go", "lines": [3, 7]}` | whole lines 3 through 7 |

- Position: a place at a line boundary of a file.
  `{"file": "a.go", "before": "text"}` and `{"file": "a.go", "after": "text"}`
  name the line that contains the text. `{"file": "a.go", "at": "start"}` and
  `{"file": "a.go", "at": "end"}` name the file's ends.
- Destination: a position, or `{"file": "new/path"}` for a file object.
- Change: one file's content before and after an action (`Path`, `Old`, `New`).
  `Old` is nil for a created file, `New` is nil for a removed file.
- Operation: the tool's name and all changes of its action. `op.Confirm(question)` asks the user a yes or no question (see Changes to the plan).
- Hook: `Before(ctx, op) error` and `After(ctx, op, err)`. Hooks run in the
  order of registration. The server stops at the first error of a `Before`.
  `Before` runs again when the client repeats its call with the user's answer.
  `After` also runs for an action whose objects did not resolve; its
  operation then has no changes.
- `change` on a file object creates a missing file, with its parent directories.
- Paths are relative to the server's root.

## Flows

The repository holds only the skeleton of the public API, without a tool, so there is no current flow.

### An applied action

![target](2026-12-01-file-actions/target-applied-action.svg)

### A refused action

![target](2026-12-01-file-actions/target-refused-action.svg)

In the refused flow the Approve hook turns the user's no into the error that `Before` returns. Any other hook refuses the same way, without the user.

Architecture check: Resolve objects reads files and writes none. Apply
changes is the one writer of Files. The Journal has one writer, the Record
hook, which runs in Run After hooks.

## Acceptance tests

| Test | Requirement | Status |
| --- | --- | --- |
| TestChange_ReplacesTheObject | 1 | skipped; failed without the skip |
| TestDelete_RemovesTheObject | 2 | skipped; failed without the skip |
| TestInsert_AddsTextAtThePosition | 3 | skipped; failed without the skip |
| TestMove_TakesTheObjectToThePosition | 4 | skipped; failed without the skip |
| TestCopy_RepeatsTheObjectAtThePosition | 5 | skipped; failed without the skip |
| TestSubstitute_ReplacesEachMatchInTheFiles | 6 | skipped; failed without the skip |
| TestObject_WithAnotherCountOfMatchesIsRefused | 7 | skipped; failed without the skip |
| TestBatch_AppliesAllActionsOrNone | 8 | skipped; failed without the skip |
| TestHook_SeesTheChangesBeforeAnyWrite | 9 | skipped; failed without the skip |
| TestHook_RefusalLeavesFilesUnchanged | 10 | skipped; failed without the skip |
| TestHook_LearnsTheOutcome | 11 | skipped; failed without the skip |
| TestApprove_AppliesOnlyAfterTheUsersYes | 12 | skipped; failed without the skip |
| TestRecord_AppendsOneEntryPerAppliedOperation | 13 | skipped; failed without the skip |
| TestLog_WritesOneLinePerOperation | 14 | skipped; failed without the skip |

The tests are in `acceptance_test.go` and call the server through the
SDK's client over an in-memory transport. Run of 2026-12-01 with the skip
lines removed, against the skeleton (excerpt; all 14 fail, and the line
numbers are those of the file without its skip lines):

```
--- FAIL: TestChange_ReplacesTheObject (0.01s)
    acceptance_test.go:23: change failed: calling "tools/call": unknown tool "change"
--- FAIL: TestObject_WithAnotherCountOfMatchesIsRefused (0.00s)
    acceptance_test.go:70: got "calling \"tools/call\": unknown tool \"change\"", failed true; want an error that names 2 matches
--- FAIL: TestHook_RefusalLeavesFilesUnchanged (0.00s)
    acceptance_test.go:106: got "calling \"tools/call\": unknown tool \"change\"", failed true; want the hook's reason
--- FAIL: TestApprove_AppliesOnlyAfterTheUsersYes (0.00s)
    acceptance_test.go:133: decline: the question "" does not name a.txt
    acceptance_test.go:131: a.txt holds "one\ntwo\nthree\nfour\n", want "one\n"
FAIL	github.com/bilus/mcp-kit	0.442s
```

The acceptance tests check one or two cases per sentence. The tests of each stage
cover the other cases: several hooks and their order, `cancel` as an answer,
a failed write, the journal's fields.

## Risks

| Risk | Why it is risky | Milestone |
| --- | --- | --- |
| The client does not support elicitation | Approve asks the user with an MCP elicitation, and not every client implements it | 1 with the SDK's client: settled, see Changes to the plan. 2 with Claude Code: open |
| A model sends an object that mixes two kinds | One argument holds five kinds of object, told apart by their fields | 2 for file and match objects; the reviews at stages 10 and 13 repeat the trial for the later kinds |
| An operation on several files is applied in part | Each file is written on its own, so `move`, `substitute` and `batch` have no single commit | 4 and 5: all changes are computed and given to the hooks before the first write, and a failed write restores the files already changed, as far as the file system allows |
| A model takes a whole-line object for exact text | `match` selects exact text, `range` and `lines` select whole lines | 3 |

## Why this order

Milestone 1 delivers one action, `change`, through every process of the
flow: objects resolved to changes without a write, hooks before and after,
the write, and the approval question. Milestone 2 adds a command, because
only Claude Code itself shows how a model fills the schema and whether the
approval question reaches the user. The other actions follow the counts
from the session log of 2026-11-30 (115 edit scripts: 93 literal
replacements, 33 ranges cut or moved, 11 inserts at an anchor, 31 renames by
regular expression in other commands).

## Milestones

| # | Win (what the user can do after it) | Requirement | Why here (one sentence) | Stages |
| --- | --- | --- | --- | --- |
| 1 | A client changes a match or a whole file, and a hook refuses or approves it | 1, 7, 9, 10, 11, 12 | Core: one action through every process of the flow, with the approval risk. | 1-5 |
| 2 | The user runs the server under Claude Code with a log and a journal | 13, 14 | Risk: only a real client shows whether the schema and the approval question work. | 6-7 |
| 3 | A client deletes text and inserts text, by range, lines and position | 2, 3 | Value: ranges and inserts at anchors were the most frequent edits after replacements. | 8-10 |
| 4 | A client moves and copies text and files | 4, 5 | Value: a model moves a block by naming two anchors, without sending the block's text. | 11-12 |
| 5 | A client substitutes by regular expression across files, and batches actions | 6, 8 | Value: substitution across files and several edits in one call need every object, so they come last. | 13-15 |

Feature flag: none. A tool is registered in the stage that completes its
action, so no client can reach an unfinished action.

## Stages

| # | Kind | Description (under 20 words) | Why here (one sentence) | Review |
| --- | --- | --- | --- | --- |
| 1 | infrastructure | Add the module, the SDK dependency, the public skeleton and the skipped acceptance tests | The tests fix the public API before any code behind it. | |
| 2 | feature | Add package internal/edit with file and match objects, and the change computation | Bottom up: the pure part has no dependency. | |
| 3 | feature | Add the operation runner: Before hooks, atomic writes, After hooks | It needs changes from stage 2 to write. | |
| 4 | feature | Register the change tool on the runner | Glue: the first action a client can call. | yes |
| 5 | feature | Add the Approve hook that asks the user by elicitation | The acceptance test asks through a registered tool. | |
| 6 | feature | Add the Log and Record hooks | They need the runner of stage 3, which calls After. | |
| 7 | feature | Add the mcp-kit command that serves a root over stdio | Claude Code starts an MCP server as a process. | yes |
| 8 | feature | Add range and lines objects that select whole lines | Bottom up for delete, which mostly removes ranges. | |
| 9 | feature | Add positions and the insert computation | Insert needs a place without text, a new kind beside objects. | |
| 10 | feature | Register the delete and insert tools | Glue for stages 8 and 9. | yes |
| 11 | feature | Add move and copy computations for text and for whole files | They need the objects of stages 2 and 8 and the positions of stage 9. | |
| 12 | feature | Register the move and copy tools with restore on a failed write | Glue, and the first operation that writes two files. | |
| 13 | feature | Add the pattern object and the substitute tool over a glob of files | It reuses the runner for many files at once. | yes |
| 14 | feature | Add the batch tool that resolves all actions before one operation | It needs every other action to exist. | |
| 15 | refactor | Regroup internal/edit by object, position and action | Each milestone adds to internal/edit, and its files then follow the order of delivery. | yes |

Reductions taken: none. Until stage 12 every registered tool changes one
file per operation, so no restore is needed before it.

The review after stage 7 runs the command under Claude Code (`claude -p`
with the server in its MCP configuration) and records how the model filled
the arguments and whether the approval question appeared. The reviews after
stages 10 and 13 repeat that trial for the new tools.

## Steps

### Stage 1

| # | Summary (at most 15 words) | Kind | Est. lines |
| --- | --- | --- | --- |
| 1.1 | Add the module with the MCP SDK and the skeleton of the public API | infrastructure | 65 |
| 1.2 | Add test helpers that connect a client to a server in memory | test | 100 |
| 1.3 | Add skipped acceptance tests for the six actions | test | 70 |
| 1.4 | Add skipped acceptance tests for expected counts and batch | test | 35 |
| 1.5 | Add skipped acceptance tests for hooks, Approve, Record and Log | test | 90 |

### Stage 2

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 2.1 | Add Object with file and match kinds that resolve to byte spans of a content | feature | 80 |
| 2.2 | Test match objects with zero, one and several matches against expect | test | 60 |
| 2.3 | Add Change, which returns the file's change for an object and its new text | feature | 50 |
| 2.4 | Test change on a match, a whole file and a missing file | test | 50 |

### Stage 3

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 3.1 | Add apply: rename a temporary file for content, remove a file, create parent directories | feature | 70 |
| 3.2 | Test apply for a changed, a created and a removed file | test | 50 |
| 3.3 | Add the runner that calls Before hooks, apply and After hooks, also for unresolved actions | feature | 70 |
| 3.4 | Test the runner's order of hooks, a refusal and a failed apply | test | 80 |

### Stage 4

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 4.1 | Register the change tool with the object's input schema | feature | 80 |
| 4.2 | Unskip the acceptance tests for change, expected counts and hooks | test | 10 |

### Stage 5

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 5.1 | Make Approve send an elicitation that names each path with its added and removed lines | feature | 70 |
| 5.2 | Refuse the operation when the client declines, cancels or lacks elicitation, with tests | feature | 60 |
| 5.3 | Unskip the Approve acceptance test | test | 5 |

### Stage 6

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 6.1 | Make Log write one line per operation with action, paths and outcome | feature | 40 |
| 6.2 | Make Record append one JSON line per applied operation | feature | 50 |
| 6.3 | Unskip the Record and Log acceptance tests | test | 5 |

### Stage 7

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 7.1 | Add cmd/mcp-kit, an stdio server with flags for root, journal and approval | feature | 70 |
| 7.2 | Document the change tool, the hooks and the setup for Claude Code in the README | cleanup | 80 |

### Stage 8

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 8.1 | Add the range object, whole lines between two anchor texts | feature | 60 |
| 8.2 | Add the lines object for a span of line numbers | feature | 40 |
| 8.3 | Test range and lines objects, with a missing anchor and lines past the end | test | 90 |
| 8.4 | Add the delete computation for text objects and for whole files | feature | 40 |
| 8.5 | Test delete on file, match, range and lines objects | test | 60 |

### Stage 9

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 9.1 | Add Position with before, after, start and end | feature | 60 |
| 9.2 | Add Insert, which returns the file's change for a position and text | feature | 40 |
| 9.3 | Test insert at each position, with a text that lacks a final newline | test | 80 |

### Stage 10

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 10.1 | Register the delete tool and document it | feature | 50 |
| 10.2 | Register the insert tool with the position's input schema and document it | feature | 70 |
| 10.3 | Unskip the delete and insert acceptance tests | test | 5 |

### Stage 11

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 11.1 | Add the copy computation from an object to a position | feature | 50 |
| 11.2 | Add the move computation, with one change when both are in one file | feature | 70 |
| 11.3 | Add move and copy of a whole file to a path | feature | 50 |
| 11.4 | Test move and copy inside one file, across files and for whole files | test | 100 |

### Stage 12

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 12.1 | Make apply restore changed, created and removed files when a later write fails | feature | 60 |
| 12.2 | Test the restore with a destination that cannot be written | test | 50 |
| 12.3 | Register the move and copy tools and document them | feature | 80 |
| 12.4 | Unskip the move and copy acceptance tests | test | 5 |

### Stage 13

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 13.1 | Add the pattern object for matches of a regular expression | feature | 50 |
| 13.2 | Add the substitute computation over the files that a glob matches | feature | 70 |
| 13.3 | Test substitute with groups, an expected total and a glob that matches no file | test | 90 |
| 13.4 | Register and document the substitute tool, and unskip its acceptance test | feature | 70 |

### Stage 14

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 14.1 | Make computations read files through a view that holds earlier changes, creations and removals | feature | 90 |
| 14.2 | Add Batch, which resolves its actions in order into one operation | feature | 60 |
| 14.3 | Test a batch with two actions on one file and with a failing action | test | 80 |
| 14.4 | Register and document the batch tool, and unskip its acceptance test | feature | 70 |

### Stage 15

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 15.1 | Move each action's computation into a file of its own | refactor | 100 |
| 15.2 | Shorten exported docstrings over 15 words that tell the caller nothing new | cleanup | 40 |

## Changes to the plan

- Step 1.2 landed with 106 lines, 6 over the limit: my check read the size script's output through a pipe and lost its exit status. Later steps go through a script that stops on it.
- Stage 2: step 2.3 is `Object.Replace`, which returns the new content. The tool builds the `Change`, because `Change` belongs to the public package and `internal/edit` cannot import it.
- Stage 3: `internal/disk.Dir` reads, writes and removes files, and the runner applies changes with it. The runner is unexported, so its tests (step 3.4) moved to stage 4 and call the `change` tool.
- Stage 5: MCP's protocol version 2026-07-28 refuses `elicitation/create` while the server handles a call. The SDK's error: `"elicitation/create" cannot be sent while serving a request on protocol version 2026-07-28: return an InputRequests map instead`. So `Operation.Session` is gone and `Operation.Confirm(question)` replaces it: the tool returns the question, the client repeats its call with the answer, and `Before` runs a second time. The question's id is a hash of the action, the question and every change, so an answer for old content does not approve new content (TestOperation_Confirm_AnswerCountsForTheSameChangesOnly). For a client on an older protocol version the SDK asks the client directly and calls the handler again. Requirement 12 is unchanged. The stage has five steps: extract the handler, add Confirm, make Approve use it, two tests.
- Stage 6 has a fourth step with tests of the journal's fields and of a failed operation's log record.
- The review planned after stage 4 runs after stage 7, together with the trial under Claude Code, to save one review round.

## Follow-ups

- Refuse a path outside the root in the server itself. Until then a hook can refuse the change of such a file, but not its read.
- Let a hook replace an operation's changes, besides refusing them.
- Objects for a language's syntax, such as a Go function by name.
- Settings for Claude Code that deny Edit, Write and shell commands that write files, so all changes go through this server.
- File modes, symbolic links and files that are not UTF-8.
- `create` and `append` tools, if the trials after stages 7 and 10 show a model failing to use `change` and `insert` for them.

## Reviews

none yet
