# Confirmation round, 2026-12-02

Reviewer: a Claude sub-agent, on a copy of commit 6fec9cc. Codex could not
run this round: its provider ended the resumed session twice with "This
content was flagged for possible cybersecurity risk".

VERDICT: CHANGES REQUESTED

## The nine findings of the first round

All nine are fixed at 6fec9cc, each measured with the first round's input.
Findings 7 and 8 have no automated test: 200 copies under a limit of 128
open files, and a replaced journal, were measured with the built command.

## New findings

1. Blocking, data loss. With `a` holding `precious\n`, a batch of
   `delete a`, `change a/b` and `change a/b/c` failed with
   `write a/b/c: not a directory`, and left `a` as an empty directory. The
   fix of finding 3 let the batch pass its resolve, and the restore cannot
   write a file where the operation made a directory.
2. Blocking, test. `TestSubstitute_AllocatesLittleForManyLines` fails under
   `go test -race`.
3. Blocking, regression. After any staged change a substitute released no
   file: a batch of one change and a substitute over 300 files failed under
   a limit of 128 open files.
4. Blocking by the rule for a hang, or a limit to document. A hook that
   calls a tool of the same server waits forever, since the server runs one
   operation at a time.
5. Note. A call whose client gave up while it waited still wrote its file.
6. Note. A file that grew between resolve and write loses the new bytes
   without an error. The reviewed commit behaved the same.
7. Note. A journal whose directory is gone gets no line, and nothing
   reports it.
8. Note. With Approve, three concurrent changes of one file asked the user
   six times, since each applied change alters the waiting questions.

## Mutations

54 mutations of the changed lines: 30 failed a test, 22 failed none, 2 did
not compile. Without a test: the cache of open files, the release of a
file, the order in `contents.stage`, the journal's file in the command, and
a long line's buffer that is not reset.

## Runs

The suite passes, also three times in a row. The suite with `-race` fails
for finding 2 alone. The properties pass with 2000 checks.
