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
13. Where the Record hook is registered, the server shall append one JSON line per applied operation, with its action and each file's edits: the offsets, the removed text and the inserted text.
14. Where the Log hook is registered, the server shall log one record per operation, with its action, its paths and its outcome.
15. When a client changes a match in a file of 64 MB, the server shall allocate less than 1 MB of memory.

All 15 sentences are drafted. Sentence 15 and the new text of sentence 13 date from 2026-12-02.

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
  | range | `{"file": "a.go", "from": "text", "to": "text"}` | whole lines, from the one line that contains `from` through the line of the first `to` after that text |

- Position: a place at a line boundary of a file.
  `{"file": "a.go", "before": "text"}` and `{"file": "a.go", "after": "text"}`
  name the line that contains the text. `{"file": "a.go", "at": "start"}` and
  `{"file": "a.go", "at": "end"}` name the file's ends.
- Destination: a position, or `{"file": "new/path"}`, a path without a file, which the server creates from the object.
- Change: one file's old content with the edits of an action (`Path`, `Old`,
  `Edits`, `Removed`). `Old` is a reader, nil for a created file, and
  `New()` returns a reader of the content after the action.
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
| TestChange_ReplacesTheObject | 1 | passes; its tool or hook dates from stage 4 |
| TestDelete_RemovesTheObject | 2 | passes since stage 12 |
| TestInsert_AddsTextAtThePosition | 3 | passes since stage 12 |
| TestMove_TakesTheObjectToThePosition | 4 | passes since stage 16 |
| TestCopy_RepeatsTheObjectAtThePosition | 5 | passes since stage 15 |
| TestSubstitute_ReplacesEachMatchInTheFiles | 6 | passes since stage 17 |
| TestObject_WithAnotherCountOfMatchesIsRefused | 7 | passes; its tool or hook dates from stage 4 |
| TestBatch_AppliesAllActionsOrNone | 8 | passes since stage 19 |
| TestHook_SeesTheChangesBeforeAnyWrite | 9 | passes; its tool or hook dates from stage 4 |
| TestHook_RefusalLeavesFilesUnchanged | 10 | passes; its tool or hook dates from stage 4 |
| TestHook_LearnsTheOutcome | 11 | passes; its tool or hook dates from stage 4 |
| TestApprove_AppliesOnlyAfterTheUsersYes | 12 | passes; its tool or hook dates from stage 5 |
| TestRecord_AppendsOneEntryPerAppliedOperation | 13 | passes; its tool or hook dates from stage 6 |
| TestLog_WritesOneLinePerOperation | 14 | passes; its tool or hook dates from stage 6 |
| TestChange_OfALargeFileAllocatesLittle | 15 | passes since stage 9; see Changes to the plan for its failure before |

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
| A model sends an object that mixes two kinds | One argument holds five kinds of object, told apart by their fields | 2 for file and match objects; the reviews at stages 12 and 17 repeat the trial for the later kinds |
| An operation on several files is applied in part | Each file is written on its own, so `move`, `substitute` and `batch` have no single commit | 5 and 6: all changes are computed and given to the hooks before the first write, and a failed write restores the files already changed, as far as the file system allows |
| A model takes a whole-line object for exact text | `match` selects exact text, a range selects whole lines | 4: the trial after stage 12 showed it, and the schema names line ends in an anchor since step 12.10 |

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
| 3 | A client changes a file that is larger than the memory at hand | 13, 15 | Architecture: every later action builds on Change, so its form changes before they exist. | 8-9 |
| 4 | A client deletes text and inserts text, by range and position | 2, 3 | Value: ranges and inserts at anchors were the most frequent edits after replacements. | 10-14 |
| 5 | A client moves and copies text and files | 4, 5 | Value: a model moves a block by naming two anchors, without sending the block's text. | 15-16 |
| 6 | A client substitutes by regular expression across files, and batches actions | 6, 8 | Value: substitution across files and several edits in one call need every object, so they come last. | 17-21 |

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
| 8 | refactor | Read and write files as streams in internal/disk, and find spans in a reader | Bottom up: the public types change after the packages below them can stream. | |
| 9 | feature | Give Change the old content as a reader with edits, and stream every hook | It needs the streaming packages of stage 8. | |
| 10 | feature | Add range and lines objects that select whole lines | Bottom up for delete, which mostly removes ranges. | |
| 11 | feature | Add positions and the insert computation | Insert needs a place without text, a new kind beside objects. | |
| 12 | feature | Register the delete and insert tools | Glue for stages 10 and 11. | yes |
| 13 | test | Add property tests: random valid actions against a model of the files, with hooks and journal | The three tools exist, and every later action joins the same state machine. | |
| 14 | test | Add property tests for invalid actions and for spans at chunk borders | Stage 13 reached 379 lines with its seventh step. | |
| 15 | feature | Add the copy tool, with edits that read their text from another content | They need the objects of stages 2 and 10 and the positions of stage 11. | |
| 16 | feature | Add the move tool with restore on a failed write, and both tools in the state machine | Glue, and the first operation that writes two files. | |
| 17 | feature | Add the pattern object and the substitute tool over a glob of files | It reuses the runner for many files at once. | yes |
| 18 | test | Add substitute and the pattern object to the state machine | Stage 17 reached 368 lines with its seventh step. | |
| 19 | feature | Join a file's changes by several actions into one change | Bottom up: a batch's later action reads the content after the earlier ones. | |
| 20 | feature | Add the batch tool that resolves all actions before one operation, and its properties | It needs every other action to exist. | |
| 21 | refactor | Give the search of a text a file of its own in internal/edit | The actions' computations stayed in the tools, so the search alone had no place of its own. | yes |
| 22 | fix | Review fixes: one operation at a time, short contents, a batch's arguments and open files, the journal's file | The final review found them. | |
| 23 | infrastructure | Run vet and the tests with the race detector on GitHub | The pull request had no check. | |
| 24 | fix | Make the test of an abandoned call independent of timing | The workflow's first run failed on it. | |

Reductions taken: none. Until stage 16 every registered tool changes one
file per operation, so no restore is needed before it.

The review after stage 7 runs the command under Claude Code (`claude -p`
with the server in its MCP configuration) and records how the model filled
the arguments and whether the approval question appeared. The reviews after
stages 12 and 17 repeat that trial for the new tools.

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
| 8.1 | Add a skipped acceptance test for a change of a 64 MB file | test | 45 |
| 8.2 | Add Dir.Open, which returns a file's content for reads at any offset | refactor | 50 |
| 8.3 | Make Dir.Write copy the content from a reader | refactor | 30 |
| 8.4 | Make Object.Spans scan a reader in chunks, with offsets of 64 bits | refactor | 90 |

### Stage 9

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 9.1 | Add Edit and Change.Edits, the spans that the change tool replaces | feature | 40 |
| 9.2 | Make Record write each edit with its offsets, removed text and inserted text | feature | 70 |
| 9.3 | Make Confirm hash the old content and the edits in one pass | refactor | 40 |
| 9.4 | Count the lines of a change from readers | refactor | 50 |
| 9.5 | Open each old content through the runner, which closes it after the hooks | refactor | 50 |
| 9.6 | Read a change's old content through one reader in String, Confirm and Record | refactor | 15 |
| 9.7 | Add Change.Removed, set for a file that the action removes | feature | 15 |
| 9.8 | Replace the contents of Change by the old content's reader and New | feature | 95 |
| 9.9 | Make New fail for edits that overlap or lie outside the old content | feature | 10 |
| 9.10 | Remove Object.Replace, which has no caller left | cleanup | 65 |
| 9.11 | Remove Dir.Read, which has no caller left | cleanup | 30 |
| 9.12 | Test New with several edits, an insert, a created and a removed file | test | 25 |
| 9.13 | Unskip the acceptance test for a 64 MB file | test | 5 |
| 9.14 | Document Change and its readers for hooks in the README | cleanup | 10 |

### Stage 10

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 10.1 | Extract counted, the matches of a text with an expected number | refactor | 20 |
| 10.2 | Add the range object, whole lines between two anchor texts | feature | 90 |
| 10.3 | Test range objects: whole lines, a missing anchor and lines longer than a chunk | test | 25 |
| 10.4 | Add the lines object for a span of line numbers | feature | 70 |
| 10.5 | Test lines objects: the last line, lines past the end and long lines | test | 20 |

### Stage 11

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 11.1 | Add Position with before, after, start and end, and the offset of an insert | feature | 75 |
| 11.2 | Test insert at each position, with a text that lacks a final line end | test | 45 |

### Stage 12

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 12.1 | Describe an operation before its old contents close | fix | 25 |
| 12.2 | Register the delete tool | feature | 45 |
| 12.3 | Test delete on match, range, lines and file objects | test | 50 |
| 12.4 | Register the insert tool with the position's input schema | feature | 45 |
| 12.5 | Test insert before, after and at the ends of a file | test | 35 |
| 12.6 | Unskip the delete and insert acceptance tests | test | 5 |
| 12.7 | Document the delete and insert tools, their objects and positions in the README | cleanup | 40 |
| 12.8 | Report a failed read of an open content with the relative path | fix | 30 |
| 12.9 | Make insert end its text with a line end at the file's end too | fix | 10 |
| 12.10 | Say in the schema that a range's anchor may hold line ends | cleanup | 5 |
| 12.11 | Record the trial of delete and insert under Claude Code | cleanup | 10 |

### Stage 13

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 13.1 | Add rapid as a dependency of the tests | infrastructure | 5 |
| 13.2 | Add a state machine that changes whole files and compares the disk with a model | test | 100 |
| 13.3 | Add actions that change and delete each match of a text, and delete a file | test | 55 |
| 13.4 | Add an action that deletes lines, by numbers or by a range derived from them | test | 35 |
| 13.5 | Add an action that inserts lines at a boundary, by an end or an anchor | test | 50 |
| 13.6 | Check each hook's view: the old and new contents, a refusal and one After per call | test | 55 |
| 13.7 | Check that the journal replays forwards to the final files and backwards to the first | test | 85 |

### Stage 14

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 14.1 | Add invalid actions, which must fail and change no file | test | 75 |
| 14.2 | Compare Object.Spans with a search in memory around the chunk's border | test | 55 |
| 14.3 | Record the property tests' runs and the split of their stage | cleanup | 10 |
| 14.4 | Take the lines object out of the tests | test | 45 |
| 14.5 | Remove the lines object, since a model miscounts line numbers | feature | 70 |
| 14.6 | Name the range alone as the whole-line object in the plan | cleanup | 5 |

### Stage 15

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 15.1 | Let an edit take its replacement from another content | feature | 35 |
| 15.2 | Export Position.Offset, and add IsFile for a position without a place | refactor | 10 |
| 15.3 | Register the copy tool: an object to a place on lines of its own, or to a new file | feature | 100 |
| 15.4 | Test copy to places and new files, and its refusals | test | 45 |
| 15.5 | Unskip the copy acceptance test | test | 5 |

### Stage 16

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 16.1 | Make apply restore the files that it changed when a later write fails | feature | 20 |
| 16.2 | Register the move tool, with one change for a move inside one file | feature | 60 |
| 16.3 | Test move inside one file, across files and for whole files | test | 45 |
| 16.4 | Test that a failed change of the source restores the destination | test | 40 |
| 16.5 | Unskip the move acceptance test, with a range in place of line numbers | test | 5 |
| 16.6 | Document the copy and move tools and their destinations in the README | cleanup | 15 |
| 16.7 | Let the state machine's actions change several files, and name its ranges and places | test | 80 |
| 16.8 | Add an action that copies or moves lines and files, with take-out-then-insert as its model | test | 70 |
| 16.9 | Add invalid copy and move calls to the state machine | test | 10 |
| 16.10 | Record stages 15 and 16 in the plan | cleanup | 10 |
| 16.11 | Record the trial of move and copy under Claude Code | cleanup | 5 |

### Stage 17

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 17.1 | Add Substitute, which finds a pattern's matches inside lines and expands a replacement | feature | 50 |
| 17.2 | Test Substitute with groups, line starts and ends, and a long line | test | 51 |
| 17.3 | Add the pattern object for the matches of a regular expression | feature | 55 |
| 17.4 | Add Dir.Glob for the files that a pattern matches | feature | 46 |
| 17.5 | Register the substitute tool for the files that a glob matches | feature | 85 |
| 17.6 | Test substitute with groups, an expected total and a glob that matches no file | test | 63 |
| 17.7 | Document the substitute tool and unskip its acceptance test | cleanup | 18 |

### Stage 18

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 18.1 | Trim a carriage return from a line's text only before a line end | fix | 6 |
| 18.2 | Add substitute and the pattern object to the state machine, with a search per line as its model | test | 63 |
| 18.3 | Add invalid substitute calls to the state machine | test | 13 |
| 18.4 | Record stages 17 and 18 in the plan | cleanup | 40 |

### Stage 19

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 19.1 | Add the pieces of a content after edits: spans of the old content, texts and other contents | feature | 80 |
| 19.2 | Build a change's new content from its pieces, as a content that a reader reads at any offset | refactor | 71 |
| 19.3 | Join a change with a later change of its new content into one change | feature | 70 |
| 19.4 | Let an operation's contents hold staged changes, so a later read gives the content after them | feature | 73 |

### Stage 20

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 20.1 | Register the batch tool, which resolves its actions in order into one operation | feature | 69 |
| 20.2 | Test a batch with actions on one file, created and removed files, and a failing action | test | 86 |
| 20.3 | Document the batch tool and unskip its acceptance test | cleanup | 12 |
| 20.4 | Split the state machine's call of a tool from the action's effect on the model | refactor | 39 |
| 20.5 | Add batches of valid actions to the state machine, which must equal their actions in sequence | test | 58 |
| 20.6 | Add batches that end with an invalid action to the state machine | test | 19 |

### Stage 21

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 21.1 | Move the search of a text in a stream into a file of its own | refactor | 76 |
| 21.2 | Shorten three exported docstrings that tell the caller nothing new | cleanup | 5 |
| 21.3 | Record stages 19 to 21 and the trial of substitute and batch in the plan | cleanup | 40 |

### Stage 22

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 22.1 | Fail the read of a content that ends before its size, in place of a shorter new content | fix | 30 |
| 22.2 | Read each line of a pattern's content into one buffer, so many lines need little memory | fix | 29 |
| 22.3 | Test that a failed read leaves the file and no temporary file behind | test | 19 |
| 22.4 | Run one operation at a time, so no operation writes over another's edits | fix | 62 |
| 22.5 | Open each file once in an operation, and see no file below a removed file's path | fix | 53 |
| 22.6 | Refuse a batch entry without the text that its tool requires, and an empty pattern | fix | 36 |
| 22.7 | Make the journal's replay check that each edit removes the text of its span | test | 17 |
| 22.8 | Open the journal's file for each line, so a replaced journal still gets its lines | fix | 21 |
| 22.9 | Refuse a file below the path of a file that the batch removes, since a failed write lost that file | fix | 10 |
| 22.10 | Release a file of a glob unless an earlier action of the batch opened it | fix | 38 |
| 22.11 | End a call whose client gave up while it waited for another operation | fix | 38 |
| 22.12 | Skip the allocation test under the race detector, and test two long lines | test | 18 |
| 22.13 | Record the final review and its fixes in the plan | cleanup | 80 |

### Stage 23

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 23.1 | Run vet and the tests with the race detector on GitHub | infrastructure | 20 |

### Stage 24

| # | Summary | Kind | Est. lines |
| --- | --- | --- | --- |
| 24.1 | Hold the abandoned call in the test until the server has cancelled it | test | 23 |

## Changes to the plan

- Step 1.2 landed with 106 lines, 6 over the limit: my check read the size script's output through a pipe and lost its exit status. Later steps go through a script that stops on it.
- Stage 2: step 2.3 is `Object.Replace`, which returns the new content. The tool builds the `Change`, because `Change` belongs to the public package and `internal/edit` cannot import it.
- Stage 3: `internal/disk.Dir` reads, writes and removes files, and the runner applies changes with it. The runner is unexported, so its tests (step 3.4) moved to stage 4 and call the `change` tool.
- Stage 5: MCP's protocol version 2026-07-28 refuses `elicitation/create` while the server handles a call. The SDK's error: `"elicitation/create" cannot be sent while serving a request on protocol version 2026-07-28: return an InputRequests map instead`. So `Operation.Session` is gone and `Operation.Confirm(question)` replaces it: the tool returns the question, the client repeats its call with the answer, and `Before` runs a second time. The question's id is a hash of the action, the question and every change, so an answer for old content does not approve new content (TestOperation_Confirm_AnswerCountsForTheSameChangesOnly). For a client on an older protocol version the SDK asks the client directly and calls the handler again. Requirement 12 is unchanged. The stage has five steps: extract the handler, add Confirm, make Approve use it, two tests.
- Stage 6 has a fourth step with tests of the journal's fields and of a failed operation's log record.
- The review planned after stage 4 runs after stage 7, together with the trial under Claude Code, to save one review round.
- 2026-12-02, on the user's request: the server reads and writes contents as streams, to support large files. `Change` holds the old content as an `*io.SectionReader` with a list of edits, and `Change.New` returns a reader of the new content. Run of TestChange_OfALargeFileAllocatesLittle without its skip, before the change: `the change allocated 134785832 bytes, want at most 1048576`. The journal of `Record` holds each edit in place of both whole contents, so sentence 13 has a new text, and sentence 15 is new. Stages 8 and 9 deliver this as a new milestone 3; the former stages 8 to 15 are now 10 to 17, and the former milestones 3 to 5 are now 4 to 6.
- Stage 9: the switch of `Change` to readers had 156 lines in one step, so it landed as steps 9.5 to 9.9, and the removals as two steps.
- Stages 10 to 12: with edits, delete and insert need no computation in `internal/edit`; each tool builds its edits from spans or from a position's offset, so the plan's delete and insert computations are part of the tools' steps. In a range, `from` must occur once, and `to` is its first occurrence after `from`. `insert` refuses a missing file and an empty text, and it adds a line end where the text would join a line.
- Stage 12 opens with a fix: since stage 9 the tool's answer was computed after the old contents closed, so it held a read error in place of the line counts. No test read the answer of `change`; TestChange_AnswersWithTheLineCounts does now.
- Trial of 2026-12-02 after stage 12, Claude Code 2.1.273 with Haiku and the three tools alone. Run 1 (five tasks that named the anchors): all five calls had valid arguments. `delete` with `from` and `to: "}"` ended at the inner loop's brace and left a stray `}`; `insert` at the end left a last line without a line end. Steps 12.9 and 12.10 answer both. Run 2 (the file's text in the prompt, "remove the whole Debug function"): the model chose `lines: [11, 16]` for lines 16 to 21 and broke the file; the insert at the end was correct. The risk "A model takes a whole-line object for exact text" stays open in a new form: a model miscounts line numbers.
- 2026-12-02, on the user's request: stage 13 adds property tests with `pgregory.net/rapid` (v1.3.0, from the local module cache). A state machine keeps a model of the files; each action picks an effect on the model first and derives the tool's arguments from it, with contents of arbitrary Unicode text. The properties: the disk equals the model after every valid action; an invalid action fails and changes no file; a hook sees the old and the new content, a refusal changes no file, and each call gives one After; the journal replays forwards and backwards; `Object.Spans` equals a search in memory. The property tests reached 483 lines, so they are stages 13 and 14, and the former stages 13 to 17 are now 15 to 19. Run of 2026-12-02 with `-rapid.checks=3000`: the three properties pass. Two planted defects at a chunk border and one in a range's end each made a property fail. The properties found no defect in the server. `move`, `copy` and `batch` join the machine in their own stages, with the properties: a failed batch changes no file, a valid batch equals its actions in sequence, and move equals copy plus delete.
- 2026-12-02, the user's decision: the lines object is removed (steps 14.4 and 14.5). In the trial a model named lines 11 to 16 for lines 16 to 21, and Claude Code's own Edit tool writes by exact text alone and uses line numbers for reads only. A range and a match remain for whole lines and exact text.
- Stages 15 and 16: the tools resolve their own edits, as delete and insert do, so stage 15 delivers copy and stage 16 move. `Edit.Source` is a reader of the replacing content, so a moved block and a copied file stay out of memory. One object goes to one destination: a match object with several matches is refused. A destination with a place inserts the object on lines of its own; a path alone must name no file, and the server creates it, so a text can become a new file and a file object's move is a rename. A file object may also go to a place. A move inside one file is one change with two edits; a place inside the object is refused. The destination is written first, and a failed write of the source puts it back. Planted defects: without the restore, the restore test fails; with the wrong order of a move's two edits, the state machine fails. A third one (a wrong line end for a last line moved to its own file's end) passed the state machine in 500 checks and fails the unit test "the whole text to the end of a file without a last line end".
- The state machine's hook must not stop the test from the server's goroutine: with `t.Fatal` there, the handler ended without an answer and the client waited forever. The hook records a failed read in its view.
- Trial of 2026-12-02 after stage 16, Claude Code 2.1.273 with Haiku and the five tools, with the file's text in the prompt: move a function to another file, rename a file, copy a function into a new file. All four calls had valid arguments, and the ranges ended with anchors that hold line ends, such as `"\t}\n}"`. One call named a place in the missing file count.go; the server answered `count.go: no such file`, and the model repeated the call with the path alone. The files were correct; the moved function left the two empty lines around it in shop.go.
- Stages 17 and 18: a pattern matches inside one line and never a line end, as in sed and vim, so `^` and `$` name each line's start and end. Go's `regexp` reads a stream for the first match alone, and a search that starts again after each match loses the text before it, which `^` and `\b` need; a search per line needs neither. A glob has the syntax of Go's `path.Match`, where `*` stays inside one directory. `substitute` refuses files without any match, and a file without a match is no part of the operation; the server closes such a file at once. The tool's computation is in the tool, as for delete and insert. Stage 17 reached 448 lines with the state machine's steps, so they are stage 18, and the former stages 18 and 19 are now 19 and 20. Planted defect: a match that ends after its first byte fails the state machine in its second test.
- Stages 19 to 21: in a batch, an action reads each file as the actions before it leave it. The server keeps one change for each file and joins a later change into it, so the hooks, the journal and the restore get edits of the file's content on the disk. For that, a content after edits is a list of pieces (spans of the old content, texts, other contents), which a reader reads at any offset; `Change.New` reads the same pieces. A file that a batch creates and then removes is no part of its operation. A batch holds no batch. The batch stage reached 461 lines, so the joined changes are stage 19 and the tool with its properties stage 20. The regroup of `internal/edit` is stage 21 and smaller than planned: the actions' computations are in the tools, so the search of a text alone moved, into `search.go`. Run of 2026-12-02: `go test -count=1 ./...` passes with no skipped test, and the properties pass with `-rapid.checks=3000`. Planted defects: an edit that drops the first of two inserted contents fails the property of valid actions after 22 tests; a removed file that a later action can still read fails the property of invalid actions after 262 tests.
- Trial of 2026-12-02 after stage 21, Claude Code 2.1.273 with Haiku and the seven tools, with the texts of shop.go and cart.go in the prompt: rename an identifier in every .go file with one substitute, then one batch that removes a function, removes the import block and adds a first line. Both calls had valid arguments: `{"object": {"file": "*.go"}, "pattern": "\\bprices\\b", "replacement": "amounts"}`, and a batch of two deletes by range and one insert at the start. Both files were correct; the removed import block left two empty lines.
- Stage 22, the final review of 2026-12-02. The first round found nine defects, all confirmed and fixed (steps 22.1 to 22.8). The largest: the server had no lock, so an operation that resolved before another one's write wrote over that operation's edits. The server now runs one operation at a time, from its first read to its last hook; a hook that calls a tool of the same server would wait forever, and the README says so. The user accepted this limit on 2026-12-02. The confirmation round found four defects in those fixes (steps 22.9 to 22.12). One was a data loss: my fix let a batch remove `a` and create `a/b`, and a failed later write then left a directory where the restore had to write `a`. The batch refuses such a path again, as before the review, and the README names the limit. Steps 22.9 to 22.12 have no reviewer's verdict, since the review ends after one confirmation round. Without an automated test: the order in `contents.stage` (no tool returns a refused edit, and the type is unexported), the limit of open files and the journal's file in the command (both measured with the built command).

- Stages 23 and 24, of 2026-12-03, after the pull request `bilus/mcp-kit#1`. The repository on GitHub is public, with `main` at the first commit. Before the push, one commit removed a local path from the first review's report. Stage 23 adds the workflow `test`: `go vet ./...` and `go test -count=1 -race ./...` on every pull request and on a push to `main`. Its first run failed in `TestChange_OfAClientThatGaveUpWhileItWaited`: the test released the first call right after the client gave up, and the server gave the lock to the abandoned call before it had cancelled that call. Locally the test failed in 53 of 600 runs with one and two processors, and in none with all processors. A ping before the release lowered that to 12 of 600 and no further, because the SDK cancels a call in a goroutine of its own, so no answer shows the client that the cancellation took effect. In stage 24 the test adds a middleware to its server, and the middleware holds the second call until its context is done. The server's code has no change. Measured: 600 of 600 runs pass; without the server's check of the context 19 of 20 runs fail; the workflow's run on the fix passes. The one run that passes without the check has the final insert before the abandoned call's write.

## Follow-ups

- Refuse a path outside the root in the server itself. Until then a hook can refuse the change of such a file, but not its read.
- Let a hook replace an operation's changes, besides refusing them.
- Stream the texts of the journal. `Record` holds each edit's removed and inserted text in memory, so a replaced file of 1 GB needs that much.
- `**` in a glob, for the files of a whole tree, with a rule for directories such as `.git`.
- `substitute` holds one open file for each file that it changes, so the operating system's limit of open files bounds one operation.
- Remove a file and create files below its path in one batch. It needs a restore that removes the directories of the failed operation first.
- Remove the directories that a failed operation created.
- Refuse the write of a file that grew or changed between resolve and write; the server detects a file that shrank alone.
- Insert with the line ends of the file: an insert into a file with CRLF adds LF.
- Report a failed write of the journal.
- Tests of the command: the journal's file, and the limit of open files.
- With Approve, concurrent operations on one file ask the user again after each applied one.
- Objects for a language's syntax, such as a Go function by name.
- Settings for Claude Code that deny Edit, Write and shell commands that write files, so all changes go through this server.
- File modes, symbolic links and files that are not UTF-8.
- `create` and `append` tools, if the trials after stages 7 and 12 show a model failing to use `change` and `insert` for them.

## Reviews

| # | When | Reviewer | Verdict | Findings | File |
| --- | --- | --- | --- | --- | --- |
| 1 | 2026-12-02, after stage 21, commit cbae741 | Codex, model gpt-6.2-sol, 131,381 tokens, 444 mutations | changes requested | 9 blocking, 2 notes | `2026-12-01-file-actions/review-1.md` |
| 2 | 2026-12-02, commit 6fec9cc | a Claude sub-agent, since Codex's provider refused the resumed session twice; 54 mutations | changes requested | the 9 fixed; 4 new blocking, 4 notes | `2026-12-01-file-actions/review-2.md` |
