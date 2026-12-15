# Tool contract

Every tool in this repo follows the rules below. They are what let the tools plug into any
agent harness, git hook or CI system without knowing about it. Changing anything on this page
needs an issue and the owner's approval first (see `CLAUDE.md`).

The tools live in the toolkit's folder, next to `verify`: `tools/` in this repo, and
`.verifier-kit/` in a project, where `install.sh` puts them (below). A path under `tools/` on
this page names a file in that folder.

## Rules for every tool

- **Input is files in the repo.** No network access, no model calls. The one planned
  exception is `interpret`, whose output is files that `spine diff` then judges. `install.sh`
  is not one of the tools: it installs them, and downloads them to do so (below).
- **No knowledge of callers.** A tool never calls aiwf, a CI API, an agent or another tool's
  internals. Callers call tools, and a tool runs no program but the adapter command `conform`
  is given.
- **Same input, same output.** Results are sorted and carry no timestamps or random ids.
- **Exit codes:** `0` no errors, `1` at least one finding at error severity, `2` usage error.
- **Output:** text by default; `--format json` for machines, in UTF-8; `--junit FILE` additionally
  writes a JUnit XML report (one test case per error, or one passing case). The report writes
  each character XML can't hold as an escape, such as `\x1b`, and a byte of a file name that isn't
  UTF-8 as `\xff`, so it always parses. `spine hash` and `spine draw` are the exceptions: they
  print hashes to copy and a drawing, not findings, and take neither option.
- **Dependencies:** `spine` uses the Go standard library plus `go.yaml.in/yaml/v4`
  (`tools/go.mod`). `tools/run_checks.py` and `tools/adapter_shim.py` use the Python standard
  library only.
- **Nothing is skipped silently.** Whatever is not checked is reported with the reason; a
  missing piece that a check needs is an error finding, never a pass.

## Findings

Text output is one line per finding, then a summary:

```
error   diverges           draft/trash role=owner: after trash(role=owner): spine expects rejected in draft, code gave ok in trashed
-- 1 errors, 2 findings
```

JSON output:

```json
{"tool": "spine", "command": "conform", "findings": [
  {"code": "diverges", "severity": "error", "where": "draft/trash role=owner", "message": "..."}
]}
```

`severity` is `error`, `warning` or `info`. Only `error` affects the exit code. Finding codes
are part of the contract: new codes may be added, existing codes are never renamed or reused.

## `spine`

| Command | Arguments | Does |
|---|---|---|
| `check` | `SPEC` | Validates the file, then: every state, event and variable combination has exactly one rule; every state is reachable; terminal states have no exits; worked examples replay to their expected end |
| `diff` | `A B [--depth N]` | Compares two spines case by case, what each case sends included, then by behavior over every sequence up to N events (default 4), reporting the shortest witness for each difference |
| `hash` | `SPEC` | Prints the whole spine's hash, `spine@hash`, then one content hash per state/event cell: `state/event@hash`. Text only: `--format` and `--junit` are usage errors |
| `draw` | `SPEC LAYOUT` | Prints the spine as an SVG drawing, its states where the layout file puts them (`drawing-layout.md`): each move to another state an edge, labelled with its event, what it sends and its condition, and every other rule an entry in a table of events by state. The same spine and layout give the same bytes. When the layout can't be drawn it prints the findings instead and exits 1. A label that overlaps something or leaves the drawing is a warning, printed on stderr in the text format, and the drawing is printed all the same. Like `hash`, `--format` and `--junit` are usage errors |
| `stale` | `SPEC CHECKS_DIR` | Finds `covers: state/event@hash` and `covers: spine@hash` citations in the files under `CHECKS_DIR`, except binary ones (a file holding a NUL byte, such as Python's compiled `__pycache__` files), and reports stale, orphaned and uncovered cells, and text meant as a citation that isn't one. A check that cites the current whole spine counts every transition as cited |
| `behaviors` | `SPEC DIR` | Replays every `.yaml` or `.yml` file in `DIR/valid/` (must be allowed) and `DIR/invalid/` (must be refused) |
| `trace` | `SPEC FILE` | Replays one behavior file; for callers that run a validator once per fixture |
| `conform` | `SPEC --adapter-cmd COMMAND [--margin K]` | Tries every case of every live state against the spine and against the code through the adapter, and reports where they differ: from the first shortest path to each state, every sequence of 1 to K+1 further steps (K is 1 unless given), each once, ending at a terminal state, a refusal or a divergence (`docs/adr/0008-conform-margin.md`). When the spine declares outputs, each step's comparison includes what the step sent (`spine-format.md`, "Outputs"). With no case to try, because the initial state is terminal or there are no events, it still runs the empty sequence, so the adapter and the start are checked. The adapter is a program that speaks the adapter protocol (below); a Python adapter's command runs it through `tools/adapter_shim.py` |
| `guard` | `POLICY --branch NAME [FILES...]` | Maps the branch to a role and reports changed files that role may not touch; reads files from stdin when none are given |

`spine` is `tools/bin/spine`, built from `tools/cmd/spine/` (`go -C tools build -o bin/spine
./cmd/spine`); `./verify` builds it on every run. `go -C tools test ./...` checks it against a
record of what it gives on every test input.

All commands except `hash` and `draw` accept `--format text|json` and `--junit FILE`. Every command that
takes a spine validates it first and stops with the validation findings if it is invalid.

The command comes first; its arguments and options follow in any order. An option is
`--name value` or `--name=value`, spelled in full and given at most once. Every argument that
starts with `-`, other than `-` alone, is an option, except after `--`, where everything is an
argument; so a value that starts with `-` is given as `--name=value`. `--depth` is a whole
number of 1 or more and `--margin` one of 0 or more, in the digits 0 to 9; the cost of a margin
grows exponentially with it. `-h` or `--help` prints a command's help and exits 0. Anything else
is a usage error: one line on stderr, naming the command and what is wrong, and exit 2.

### Finding codes

| Code | Severity | From | Meaning |
|---|---|---|---|
| `spec-unreadable` | error | all | an input file (spine, reading, behavior file, policy, layout) can't be read, isn't UTF-8 or isn't YAML, gives a key twice in one mapping, or escapes a surrogate such as `"\ud800"`; or a check file `stale` searches can't be read |
| `spec-shape` | error | all | a section of an input file has the wrong type, or a name or value isn't text |
| `missing-key` | error | all | a required key of an input file is missing |
| `unknown-key` | error | all | a key outside an input file's format, or a key that isn't text |
| `yaml-boolean-key` | error | all | a key YAML read as a boolean (`on`, `off`, `yes`, `no`) |
| `yaml-boolean-value` | error | all | a value YAML read as a boolean where a name was meant |
| `bad-value` | error | all | a value outside its closed set, such as a state kind, a `terminal` that isn't true or false, a role the policy does not define, an `expect` that isn't a declared state, or a layout's state or edge the spine doesn't have |
| `listed-twice` | error | all | an event, an output, or a value of one variable, listed more than once in a spine or reading |
| `bad-outcome` | error | all | a rule without exactly one outcome |
| `bad-condition` | error | all | a condition outside the condition language (`spine-format.md`) |
| `bad-step` | error | all | a step in a worked example or behavior file that isn't `event var=value ...`, names an undeclared event, or doesn't give each declared variable exactly once, with one of its values, and no other variable |
| `unknown-state`, `unknown-event`, `unknown-output` | error | `check` | a rule or `initial` names something undeclared |
| `undecided-cell` | error | `check` | no rule at all for a state and event |
| `missing-case` | error | `check` | no rule matches some variable values |
| `overlap` | error | `check` | two rules with different outcomes match the same case |
| `terminal-has-exit` | error | `check` | a terminal state has a transition out |
| `unreachable` | error | `check` | no event sequence reaches a state |
| `example-fails` | error | `check` | a worked example ends somewhere else |
| `only-in-a`, `only-in-b` | error | `diff` | a state, event or output exists in one reading only |
| `initial-differs` | error | `diff` | the readings start in different states; every sequence then starts apart, so the behavior comparison stops there |
| `vars-differ` | error | `diff` | the readings declare different variable names, or different values for one; the order of the values doesn't count |
| `case-disagrees` | error | `diff` | the readings decide a case differently, or send something different in it |
| `behavior-differs` | error | `diff` | a shortest event sequence on which the readings end differently |
| `stale-check` | error | `stale` | a check cites a cell, or the whole spine, whose hash has changed |
| `orphan-check` | error | `stale` | a check cites a cell that no longer exists |
| `bad-citation` | error | `stale` | text meant as a citation that isn't one, such as `covers` without its colon (`spine-format.md`); `where` is the file and line |
| `uncovered` | info | `stale` | a transition no check cites |
| `behavior-refused` | error | `behaviors` | a file in `valid/` is refused |
| `behavior-allowed` | error | `behaviors` | a file in `invalid/` is allowed |
| `no-behaviors` | warning | `behaviors` | no behavior files found |
| `behaviors` | info | `behaviors` | how many files were checked |
| `refused` | error | `trace` | the behavior is refused |
| `spine-unsound` | error | `trace` | the spine fails `check` |
| `diverges` | error | `conform` | code and spine disagree; the message carries the sequence, and, when the spine declares outputs, what each side sent, as `ok / send_mail` |
| `untried-case` | error | `conform` | a case no run tried, because the code diverged on the way to its state; the message names that divergence, as `not tried: the code diverged on the way to shipped, at packed/ship`, or says the code doesn't start in the initial state |
| `coverage` | info | `conform` | sequences run, the margin, and cases exercised |
| `adapter-failed` | error | `conform` | the adapter command can't be started, exits before replying, breaks the protocol, replies `{"error": ...}` to `new` or `observe`, or replies to `apply` without the outputs the spine declares; the shim does when a Python adapter's `new()` or `observe()` raised, and exits before replying when the file can't be imported or lacks a function, or `outputs()` raised. `conform` stops there |
| `layout-overlap` | warning | `draw` | a label overlaps a label, a state or an edge; an edge runs through a state; a state overlaps another; or a table entry is wider than its column even with its state alone in a block |
| `layout-outside` | warning | `draw` | a label or a state leaves the drawing |
| `path-denied` | error | `guard` | a deny pattern for the role matches a changed file |
| `path-not-allowed` | error | `guard` | no allow pattern for the role matches a changed file |
| `unknown-role` | error | `guard` | no branch pattern matches |
| `role` | info | `guard` | which role the branch mapped to |

## The adapter

A program that speaks the adapter protocol (below), owned by the oracle side;
`conform --adapter-cmd COMMAND` runs it. In Python it is a file with three functions, and a fourth
when the spine declares outputs, which `tools/adapter_shim.py` serves over the protocol:

- `new()` returns a handle to a fresh instance of the system under test, in the spine's initial state.
- `apply(handle, event, env)` performs one spine event, with `env` holding the variable values
  (for example `{"role": "editor"}`), and returns `"ok"` or `"rejected"`. Any exception counts as a divergence.
- `observe(handle)` returns the name of the spine state the system is in, read from its real data.
- `outputs(handle)`, optional, returns the list of what the last `apply()` sent to other systems,
  by the names the spine declares: `["send_mail"]`, or `[]` for nothing (#116). It is read from
  what the system really did: a call caught on its way out, an outbox compared before and after,
  the commits the step added. The shim calls it after each `apply()` that returns.

An exception from `new()`, `observe()` or `outputs()`, or while importing the file, is
`adapter-failed`, not a divergence: without a fresh instance, or a reading of its state or of
what it sent, there is nothing to compare.

The shim runs in a Python process of its own, the one its command line names. The adapter's
printing goes to stderr, and what `apply()`, `observe()` and `outputs()` return reaches `conform` as
JSON. It must be text, and a list of text from `outputs()`: anything else is `adapter-failed`, as
is a value JSON can't encode, such as a set, which makes the shim fail.

The adapter translates and never decides whether an action is allowed.

### The adapter protocol

`spine conform --adapter-cmd COMMAND` runs the adapter as a program, so the code under test can
be in any language. COMMAND is one string, split by shell quoting rules and run without a shell
(no pipes, variables or globs), in `conform`'s working directory and environment. Its first word
names the program, as in a shell: a name with a `/` is a path, and any other name is looked for in
each folder of `PATH` in turn, or of `/bin:/usr/bin` when `PATH` is unset.

`conform` writes one JSON request per line to the program's stdin and reads one reply per line
from its stdout, a line ending at `\n` or at the end of the output. A reply is standard JSON
(RFC 8259) in UTF-8. The program must flush stdout after every reply. Its stderr is its own;
`conform` passes it through and never reads it.

| Request | Reply | Same as |
|---|---|---|
| `{"op": "new"}` | `{"ok": true}` | `new()`: a fresh instance in the spine's initial state; it replaces the previous one |
| `{"op": "apply", "event": "trash", "env": {"role": "owner"}}` | `{"result": "ok"}` or `{"result": "rejected"}`, with `"outputs": ["send_mail"]` beside it when the adapter reports what the step sent | `apply()`, and `outputs()` when it is defined, on the current instance |
| `{"op": "observe"}` | `{"state": "draft"}` | `observe()`, on the current instance |

There are no handles: a program holds one instance at a time. Any request may instead get
`{"error": "<what went wrong>"}`. For `apply` that counts as a divergence, as an exception from
`apply()` does, and the text appears as `crashed (<text>)`; for `new` or `observe` it is
`adapter-failed`. A program replies `{"error": ...}` to a request it does not recognize.

When the spine declares outputs, every reply to `apply` but an error gives `outputs`, a list of
what the step sent, `[]` for nothing, and `conform` compares it with what the spine's rule sends:
an output too many, too few or other than the rule's is a divergence, and so is a refused step
that sends anything. A reply without `outputs` is then `adapter-failed`, not "nothing". When the
spine declares none, `outputs` may still be given: it is read, and compared with nothing.

`conform` starts the program once, before the first `new`, and closes its stdin when done; the
program then exits. When the program's output ends before a reply, which then can't come,
`conform` closes its stdin too, and waits for it to exit, so that its own exit status is
reported. Each of these is `adapter-failed`, after which `conform` stops the program:
it can't be started, it exits before replying, a reply is not UTF-8 or not JSON, or a reply has
the wrong shape: other keys, more than one key (but `outputs` beside `result`), a key given twice,
anything but `true` for `ok`, anything but text for `result`, `state` and `error`, or anything but
a list of text for `outputs`. There is no timeout: a program that
never replies makes `conform` wait.

`tools/adapter_shim.py ADAPTER_FILE` serves a Python adapter over this protocol unchanged, for
example `--adapter-cmd "python3 tools/adapter_shim.py conformance/adapter_notes.py"`. It sends
the adapter's own printing to stderr. When the adapter can't be imported or doesn't define
`new()`, `apply()` and `observe()`, it exits 1 with one line on stderr,
`adapter_shim: ADAPTER_FILE <reason>`, before replying to `new`; when `outputs()` raises, it does
the same before replying to that `apply`.

## The policy file

```yaml
branches:              # first matching pattern wins
  "build/*": builder
  "spec/*": spec-author
  "*": person
roles:
  builder:
    allow: ["src/*", "docs/*", "README.md"]
    deny: ["spec/*", "checks/*", ...]
```

A changed file fails if any `deny` pattern matches, or if no `allow` pattern does. In a pattern,
`*` is any text, `/` included, `?` one character, and `[...]` one character in a set or `[!...]`
one not in it; in a set, `a-z` is a range (a backwards one holds nothing), and `]` first or `-`
first or last is itself, and a `[` never closed is itself. `branches` and `roles` are required
and nothing else is allowed; every role a branch pattern names must be in `roles`, and a role
holds only `allow` and `deny`, each a list of patterns and each optional, so a role given as
null holds neither. Anything else is a finding.

## `./verify`

`./verify [ROOT] [--full]`. A root is a folder laid out like a project, with `spec/`,
`checks/`, `conformance/`, `src/` and `mutation/`; every path below is relative to it. A
relative ROOT is taken from the caller's working directory. Without ROOT, the roots are every
`examples/*/` folder in turn (sorted) when the folder `verify` is in has no `spec/` but has
`examples/*/`; otherwise the root is that folder itself.

`./verify` is a short Bash script. First it builds the toolkit's `spine` and `verify`, from the
toolkit's folder next to it, `.verifier-kit/` when there is one and `tools/` otherwise:
`GOWORK=off go -C <folder> build -trimpath -o bin/ ./cmd/spine ./cmd/verify`, so that a Go
project's own `go.work` leaves it alone. Every step below runs that `spine`. When the build fails, or Go is missing, it prints `FAIL  spine and verify built` with
the reason and exits 1 before any other step. Otherwise it runs `bin/verify` in that folder with
its arguments, which does the rest.

Runs, per `spec/<machine>/spine.yaml`: `check`, then `behaviors` over `spec/<machine>/behaviors`,
`stale` over `checks/<machine>`, `conform` with the machine's adapter at its margin, compared with
the machine's record when it has one, and `draw` with
`spec/<machine>/drawing.yaml`, whose output must be `spec/<machine>/drawing.svg` byte for byte;
`draw`'s warnings are not shown. Then the content
checks, and with `--full` the mutants. The adapter and the content checks are commands, in any
language; the mutants are data, or a mutation tool's command:

| Piece | File | Run |
|---|---|---|
| the adapter, per machine | `conformance/adapter_<machine>.cmd` | its line given to `conform --adapter-cmd`, with `conform` run from the root |
| the margin, per machine, if set | `conformance/margin_<machine>` | its number given to `conform --margin`; 1 without the file |
| the record, per machine, if kept | `spec/<machine>/conform.expected` | compared with `conform`'s run, which then passes or fails by it (below) |
| the content checks, if written | `checks/run.cmd` | from the root; skipped without the file |
| mutation, under `--full` | `mutation/mutants.yaml`, and each `mutation/mutate_<name>.cmd` | the list by `verify`, below; each command from the root |

A `.cmd` file holds one command line, read as `--adapter-cmd` reads one: split by shell quoting
rules and run without a shell. One line ending, `\n` or `\r\n`, may follow it. A file that can't
be read, is empty, holds a second line, or can't be split is `bad-command`, and so is a checks or
mutation command whose program can't be started; an adapter's is `conform`'s `adapter-failed`.
The command runs from the root, with `./verify`'s environment, with the toolkit's folder first
on `PATH`, so that a line can name a helper such as `adapter_shim.py` or
`run_checks.py` alone, and with `VERIFY_SPINE`, the command line that runs the toolkit's
`spine` (absolute paths, quoted by shell rules). It sets nothing for any language: a Python
line puts `src/` on the import path itself, for example
`env PYTHONPATH=src adapter_shim.py conformance/adapter_notes.py`, and finds Python on `PATH`.
A content-check command passes when it exits 0, which must mean that at least one check
ran and every one passed: a command that finds no checks must fail. A mutation command, for a
mutation tool, passes when it exits 0, which must mean that at least one mutant ran and every one
was caught; it runs the oracle on each mutant itself, through `VERIFY_SPINE`. Either one's output
is shown when it fails.

A margin file holds one whole number of 0 or more, in the digits 0 to 9, on one line, with one
line ending at most after it (#144). A larger margin finds hidden state a smaller one misses, at
a cost that grows exponentially with it (`docs/adr/0008-conform-margin.md`). Every run of a
machine's `conform` uses it, under `--full` too. A file that can't be read or holds anything else
is `bad-margin`, and `conform` doesn't run.

A record, `spec/<machine>/conform.expected`, is kept while the spine is ahead of the code (#136).
It holds the `error` lines of a `conform` run, `diverges` and `untried-case` only, as `conform`
prints them, and lines that are comments, starting with `#`, or blank. The line after each
`diverges` line classifies it, as `# change, <where it is decided>` or `# defect, <tracker item>`:

```
error   diverges           packed/ship: after pay() -> pack() -> ship(): spine expects ok in shipped, code gave rejected in packed
# change, chapter.md §2
error   untried-case       shipped/pay: not tried: the code diverged on the way to shipped, at packed/ship
```

For a machine with a record, the step is `<machine>: code matches its record`. It runs `conform`
as it would without one, then compares the run's `error` lines with the record's, as sets, with
runs of spaces made one; comments and blank lines aren't compared. The step passes when the two
are equal, and its line says what the record holds, as
`ok    orders: code matches its record at margin 1, 1 divergence and 10 untried cases`. Each line
only in the run is `not-recorded`, and each line only in the record is `not-reproduced`, with its
line number. When `conform` stops at `adapter-failed`, which a record can't hold, exits other than
0 or 1, or can't be started, nothing is compared, and the step fails with `conform`'s output, as
without a record. A record that can't be read, isn't UTF-8, holds any other line, or has a
`diverges` line without its classification is `bad-record`, a line for each problem, and
`conform` doesn't run. `conform`'s JUnit report is its own: for a machine with a record, it lists
the recorded findings as failures too.

`mutation/mutants.yaml` is a YAML list of mutants, read as the spine format reads every file
(`spine-format.md`, "Text only": quote a `find` or `replace` YAML would read as something else),
each a mapping of exactly four texts: `name`, which no other mutant in the list has; `file`, a
path under `src/`; `find`, which must occur in that file exactly once; and `replace`, which
takes its place:

```yaml
- name: edits are stored in upper case
  file: src/notes_app.py
  find: 'note.text = text'
  replace: 'note.text = text.upper()'
```

Under `--full`, `verify` runs the steps that read `src/`, each machine's `conform` at its margin,
compared with its record when it has one, and the content checks, without JUnit reports, on the code as it is and then on each mutant. They run
from one temporary copy of the root, but for its `.git`, made once per run and removed after, so
that they find every file and folder they find in the root, such as a manifest, its
dependencies and its build (#113). Before each run the copy gets a fresh copy of the root's
`src/`, with the mutant's one edit made: no earlier mutant survives into a run, and the root
itself is never written to. If any of them fails on the code as it is, the step reports
`oracle-fails` and no mutant runs. A mutant is killed when any of them fails, a command by exiting
other than 0 and a machine with a record by a difference from it, and survives when all pass; it is stale when its `find` doesn't occur exactly once in its `file`,
or the file can't be read. The step, `mutants killed (mutants.yaml)`, passes when every mutant
is killed. Under it is a line per mutant, then `-- <errors> errors, <mutants> mutants`; output
from a copy names the root's folder, not the copy. A list that isn't one of such mappings, or
holds no mutants, is `bad-mutants`, a line per problem, and no mutant runs. A root may hold the
list and commands both; each runs as its own step.

With `VERIFY_BASE` set it
first runs `guard` over the diff, once, with the `policy.yaml` next to `verify`, whatever the
roots are. Output is one `ok`, `FAIL` or `skip` line per step, with error lines under failing
steps, and a final `--` summary line. The line of a `conform` step that runs names its margin,
as `ok    notes: code conforms to spine at margin 1`; the summary names the step without it. When
every step passes and a machine has a record, the summary says what the records hold, over every
root: `-- all steps passed, with 17 divergences and 14 untried cases recorded`. A root other than the folder `verify` is in starts with a
`== <root>` line, and its failed steps are named `<root>: <step>` in the summary. JUnit
report names then start with the root, slashes turned into dashes. Environment:
`VERIFY_BASE`, `VERIFY_BRANCH`, `VERIFY_REPORTS`, `VERIFY_VERBOSE`. Exit codes as above; more
than one ROOT, or a ROOT that is not a folder, is a usage error.

Every step that does not run prints `skip  <step> (<reason>)`: the guard without `VERIFY_BASE`,
behaviors without `spec/<machine>/behaviors/`, `stale` without `checks/<machine>/`, the drawing
without `spec/<machine>/drawing.yaml`, the content checks without `checks/run.cmd`, as
`skip  content checks (no checks/run.cmd: data, counts and timing are unchecked)` (#148),
mutation without `--full`, and (in one line) a machine's
remaining steps when its spine is not sound. A missing piece, or one given wrongly, is an error
instead, reported per root, and so is a mutant the oracle doesn't catch:

| Code | Severity | From | Meaning |
|---|---|---|---|
| `no-machines` | error | `./verify` | no `spec/*/spine.yaml` at all, including an `examples/*/` folder without `spec/` |
| `no-adapter` | error | `./verify` | a machine has no `conformance/adapter_<machine>.cmd` |
| `bad-margin` | error | `./verify` | `conformance/margin_<machine>` can't be read, or holds no whole number of 0 or more on one line |
| `bad-record` | error | `./verify` | `spec/<machine>/conform.expected` can't be read or isn't UTF-8, holds a line that is none of a `diverges` or `untried-case` error line, a comment or a blank, or has a `diverges` line without its classification on the next line |
| `not-recorded` | error | `./verify` | an `error` line of a machine's `conform` run that its record doesn't hold; the message gives the line |
| `not-reproduced` | error | `./verify` | a line of a machine's record that its `conform` run didn't print; `where` is the record and the line's number |
| `no-drawing` | error | `./verify` | a machine has `spec/<machine>/drawing.yaml` but no `drawing.svg` beside it, or it can't be read |
| `stale-drawing` | error | `./verify` | `spec/<machine>/drawing.svg` is not what `spine draw` prints from the spine and its layout; the message says how to write it again |
| `no-checks` | error | `run_checks.py` | no `test_*` functions under the folder, which may be missing; `./verify` reported it for a missing `checks/run.cmd` until #148, and now skips the step |
| `no-mutation` | error | `./verify --full` | no `mutation/mutants.yaml` and no `mutation/mutate_*.cmd` |
| `bad-command` | error | `./verify` | a `.cmd` file can't be read, is empty, holds more than one line, or can't be split; or a checks or mutation command's program can't be started |
| `bad-mutants` | error | `./verify --full` | `mutation/mutants.yaml` can't be read, isn't YAML, isn't a list of mutants or holds none; or a mutant lacks `name`, `file`, `find` or `replace`, holds another field or a value that isn't text, has an empty `name` or `find`, a `file` outside `src/`, or another mutant's name |
| `oracle-fails` | error | `./verify --full` | a step that reads `src/` fails on the code as it is, so no mutant runs; names those steps and the first problem found |
| `mutant-killed` | info | `./verify --full` | a step failed on the mutant; names those steps and the first problem found: the first `error` line in this format that a failing step printed, if any |
| `mutant-survived` | error | `./verify --full` | every step passed on the mutant |
| `mutant-stale` | error | `./verify --full` | the mutant's `find` doesn't occur exactly once in its `file`, or the file can't be read |

`ambiguous-piece`, for a piece given both as a Python file and as a command, is retired: with
one form per piece it can't arise (#69). It is never reused.

`tools/run_checks.py` follows the same exit codes and line format.
`run_checks.py` reports `check-failed` (error) for a `test_*` function that raised, with the
exception's last line, and `check-unloadable` (error) for a `test_*.py` file it can't import,
then runs the other files, and `no-checks` when it finds no checks at all, as a checks command
must. It takes one argument, the folder, `checks` when none is given; a Python example's
`checks/run.cmd` is `env PYTHONPATH=src run_checks.py checks`.

## Installing

`install.sh`, run in a project's root, installs the toolkit or updates it:
`curl -fsSL https://raw.githubusercontent.com/23min/verifier-kit/main/install.sh | bash`.

- **What it installs:** the latest release, a tag `vX.Y.Z`, unless it is given one, or a commit:
  `... | bash -s -- v0.2.0`. `bash install.sh --from DIR` installs from a checkout instead, with
  no network.
- **What it writes:** `verify` at the root, and `.verifier-kit/` beside it: `tools/` without its
  tests, their inputs, its built programs and Python's caches, plus a `.gitignore` for those
  and `VERSION`: the release and its commit, the commit, or `checkout DIR`. Nothing else
  changes. A project commits both, so that its gates run the toolkit it holds.
- **An update** replaces `verify` and `.verifier-kit/` whole, so a file gone from the toolkit
  goes from the project too, and says from which version to which. If it fails part way, the
  old ones stay.
- **It refuses,** and changes nothing, when `verify` or `.verifier-kit/` is already there
  without a `.verifier-kit/VERSION`: something else put it there.
- **The network:** `git` lists the tags at `https://github.com/23min/verifier-kit`, and curl
  downloads one commit's archive from `https://codeload.github.com`. It needs Bash, curl, tar,
  gzip and `git`, and is the one part of the toolkit that downloads. A commit is installed as
  given: GitHub serves a fork's commits at the same address, so name a release unless you know
  the commit.
- **Exit codes:** `0` installed or updated, `1` refused or failed, `2` misuse.

## Known gaps

- No SARIF output yet.
- An adapter command that never replies makes `conform` wait; there is no timeout.
- `guard` trusts the branch name; protect branch patterns in the forge.
