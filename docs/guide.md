# Using verifier-kit in your own project

This guide takes a project from nothing to gated builds: an oracle you own (a spine, its checks
and an adapter) and a builder, a coding agent or a person, who may change only the code, checked
by `./verify` from a git hook, CI and, for an agent, a hook in its harness. It says, step by
step, what an LLM can do for you and what you have to do yourself, and why.
[The introduction](introduction.md) explains each of these parts first, in order.

## The short path

`./verify`'s verdict rests on the spine and on a run of the code against it, so start there. Six
steps make a working oracle:

1. Install the toolkit (step 1).
2. Choose one lifecycle (step 2).
3. Write `spec/<machine>/spine.yaml`, get `spine check` to pass, review it case by case and merge
   it (step 6).
4. Write the adapter (step 8).
5. Decide how you make sure `./verify` passed on the code you keep and that you see every change
   to the oracle (step 11, its table).
6. Build until `./verify` passes (step 12).

`./verify` then tries every case of the spine against the code. A step it has nothing for prints
a skip line, such as `skip  content checks (no checks/run.cmd: data, counts and timing are
unchecked)`. Add the rest when you need it:

| Add | When |
|---|---|
| the chapter, two readings and your answers (steps 3 to 5) | the feature is described in prose, or more than one person decides it |
| the audit (step 3, prompts B1 to B3) | an existing system whose docs, history and code may disagree |
| behaviors (step 7) and the drawing (step 6) | the spine gets hard to review by reading it |
| content checks (step 9) | data, counts, timing, or two parties at once matter |
| mutants (step 10) | you want to know that the oracle catches planted bugs, and that the adapter hides none |
| the hooks, the path guard and CODEOWNERS (step 11) | an agent builds the code, or other people can merge |

The steps below are in the order a full oracle is built; each optional one says when to add it.

The split follows the design's principles (`docs/design.md`):

- **You own the oracle; the builder never touches it** (principle 3). Everything that judges the
  code, the chapter, spine, behaviors, adapter, checks and mutants, is yours, however much of it
  an LLM drafts.
- **Models may raise doubts, never clear them** (principle 4). An LLM may find, explain and list
  every open question; only you answer one.
- **Independent readings, and checks from the intent.** The two readers are different models
  that never see the code or each other. Checks and behaviors are written from the chapter, not
  from the code: checks that share a source with the code prove consistency, not intent.

So an LLM can do nearly all the writing. What stays with you:

- what you want, said to the spec partner;
- the answer to every question the readings raise, and, for an existing system, to every
  conflict its audit finds;
- each approval of the oracle: the chapter, the spine, the behaviors, the adapter, the checks and
  the mutants, each a reviewed merge;
- how you make sure `./verify` passed on the code you keep, and that you see every change to the
  oracle (step 11).

Use a separate LLM session for each role below, and never the builder's session for any part of
the oracle. Each step has a prompt to start that session, under [Prompts](#prompts).

## 1. Install the toolkit

In the project's root:

```sh
curl -fsSL https://raw.githubusercontent.com/23min/verifier-kit/main/install.sh | bash
```

It writes `verify` at the root and the toolkit in `.verifier-kit/` beside it, from the latest
release, and records which in `.verifier-kit/VERSION`. Commit both, so that CI and the hooks run
the toolkit the project holds. The same line updates them; `... | bash -s -- v0.2.0` installs a
given release. To read the script before it runs, download it first and run it with
`bash install.sh`. It needs Bash, curl, tar, gzip and `git`; `./verify` then needs Go 1.27, and
its first build downloads one Go module. What it writes, refuses and records is in the tool
contract, "Installing" (`docs/reference/tool-contract.md`).

- **An LLM:** an agent can run the line and commit the result.
- **You:** nothing.

## 2. Choose one lifecycle

Pick one thing in the code with a few named states, events that move it between them, and a few
variables with small sets of values, such as a role: an order, an invoice, a document under
review. Every non-terminal state, event and combination of values is one case the spine decides
and `./verify` tries, so keep them few. One lifecycle is one machine; the toolkit checks each
machine alone (`docs/introduction.md`, "Limits").

A spine decides each case by its state, event and values alone. If an event's result also depends
on something else, such as an earlier event that no state records, the lifecycle needs a state or
a variable for it, or a different definition of the event.

- **An LLM** reads the code and proposes candidates (prompt [A](#a-finding-a-lifecycle)).
- **You** choose one, and its name: the machine's folder name, such as `order`.

## 3. Write the chapter

Add this step when the feature is described in prose, or more than one person decides it. On the
short path you write the spine directly (step 6).

`spec/<machine>/chapter.md` says in prose what the lifecycle must do, using only the names in its
glossary. This repo's examples use seven sections, a good shape to start from: 1. Glossary,
2. the process, 3. What must hold, 4. Scenarios, 5. Assumptions, 6. Not covered, 7. What the
lifecycle does not show (`examples/README.md`). What you haven't decided goes in the section it
belongs to, marked "Open question:", not smoothed over. When a step sends something to another
system, such as a mail or a commit, the glossary names it as an output, and section 2 says what
each step sends (`docs/reference/spine-format.md`, "Outputs", in releases from v0.3.0, the first
with outputs).

- **An LLM**, the spec partner, drafts it with you, asks what it needs, and marks its open
  questions (prompt [B](#b-the-spec-partner)).
- **You** say what you want, and approve the chapter by a reviewed merge.
- **Why:** the chapter is your intent; everything after it is checked against it.

**For an existing system,** what it should do is already written in many places, and they
disagree. Start the chapter from an audit of them, in three sessions:

1. **The docs reader** reads what says what should be true: the docs, specs, ADRs and recorded
   decisions, but not the code or its history. It writes `spec/<machine>/audit/docs.md`: each
   claim a source makes about a case of the lifecycle, numbered, with where it says so and its
   date; the conflicts among them; the cases none covers; and the names that don't fit the
   lifecycle's (prompt [B1](#b1-the-docs-reader)).
2. **The history reader,** if you opt in, reads what happened: every commit that touches the
   lifecycle's files, the issues and pull requests they cite, and the code, which it may run,
   giving the command and what it printed. It writes `spec/<machine>/audit/history.md` in the
   same shape, with each case's changes over time, and each case whose result depends on
   something the lifecycle's names don't hold (prompt [B2](#b2-the-history-reader)). Opting
   in makes the audit longer and raises more questions; in exchange, drift and decisions never
   written down come to light.
3. **The spec partner** lines the two up case by case and asks you about every conflict, every
   case neither covers, every name that doesn't fit and every result that depends on more than
   the names: how should the system behave, with each source's answer as an option, picking
   none. Last, it asks whether the claims no question settled stand. It records each answer in
   `spec/<machine>/audit/decisions.md` (`docs/reference/records.md`, "The audit's decisions"),
   and then writes the chapter with you (prompt [B3](#b3-the-spec-partner-after-an-audit)).

Both readers get the lifecycle's names from step 2, so that their tables line up, and neither
sees the other's: one reader holding both would reconcile them quietly, and that call is yours
(principle 4). The code is one source among the others, what was built rather than what is
right; where your answers differ from it, `./verify` shows each case once the adapter exists
(step 8). For each answer that makes a doc wrong, the spec partner drafts one item for your
tracker, such as an issue, listing those docs and quoting the answer, unless an item already
covers them; you file it, and `decisions.md` cites it. A doc you leave as it is, such as an
accepted ADR or a dated draft, is recorded with why it stays. Correct the others in changes of
their own after the spine is ratified, so that its review stays about what you want.

- **Two LLMs** read, each in its own session, and the spec partner asks.
- **You** choose whether to opt in, answer every question, possibly with something no source
  says, and file the items.
- **Why:** the sources disagree where behavior drifted, or was decided or built badly. Each
  conflict is a decision about what you want, made now and written down.

## 4. Two readings

With a chapter (step 3), two models each turn it into a spine without seeing the code or each
other.

1. Copy an example's reader prompt into `spec/<machine>/readings/prompt.md`, for example notes'
   from the release you installed:
   `https://raw.githubusercontent.com/23min/verifier-kit/v0.6.0/examples/notes/spec/notes/readings/prompt.md`.
   In its rule 1, change `machine: note` to your machine, and say how many variables the
   glossary declares. When the glossary names outputs, rule 1 also says how to write them, as
   oban_job's does: "Declare […] the glossary's outputs under `outputs:`. Give every rule that
   moves or stays `outputs:` with what its step sends, `[<output>]` or `[]` for nothing; where
   the chapter doesn't say what a step sends, the rule is undecided (rule 3)."
2. For each reader, fill the prompt in: replace `{chapter}` with your chapter's text, and
   `{spine_format}` with the spine format's text, from
   `https://raw.githubusercontent.com/23min/verifier-kit/v0.6.0/docs/reference/spine-format.md`.
3. Give each reader only that, and save each reply, unedited, as `reading-a.yaml` and
   `reading-b.yaml`, under a header that names the reader and what it was given
   (`docs/reference/records.md`, "A reading's header").

A reader leaves a case it can't decide out, with an `# undecided:` comment.

- **Two LLMs, on different models,** do the reading; each sees only its filled-in prompt.
- **You** start them, or have an agent with access to both models start them.
- **Why:** two independent readings show where the chapter can be read two ways (principle 3);
  readers on the same model tend to share a misreading.

## 5. Find the questions, and answer them

With two readings (step 4):

```sh
./verify            # once, to build .verifier-kit/bin/spine; it fails, as nothing is there yet
.verifier-kit/bin/spine diff spec/<machine>/readings/reading-a.yaml spec/<machine>/readings/reading-b.yaml
.verifier-kit/bin/spine check spec/<machine>/readings/reading-a.yaml
.verifier-kit/bin/spine check spec/<machine>/readings/reading-b.yaml
```

Each of these raises questions, and together they find them all:

- `spine diff` gives every case the readings decide differently, with its shortest witness, such
  as "after publish, trash, restore by an editor: A says rejected, B says active".
- `spine check` gives every case a reading left undecided (`undecided-cell`, `missing-case`).
  When both readings leave the same case out, only `spine check` shows it.

Each one is a place where the chapter didn't say what you meant.

- **An LLM** explains each question: what each reading decides, and what each answer would mean.
  It suggests an answer only where the chapter implies one, quoting the text; where the chapter
  is silent, it sets out the options and picks none (prompt [C](#c-the-questions)).
- **You** answer every question, and write each answer back into the chapter, so that the
  chapter and the spine say the same thing. The readings needn't be made again: each keeps
  citing the chapter it was made from. Record the answers where the spine's header can cite
  them (`docs/reference/records.md`, "The answers").
- **Why:** a silent case is a decision about your intent. A model's suggestion there would be its
  guess at what such systems usually do, accepted under your name (principle 4).

## 6. Ratify the spine

`spec/<machine>/spine.yaml` is a reading with your answers in it. `spine check` must pass: one
rule for every non-terminal state, event and combination of values, and no state unreachable. On
the short path, with no chapter or readings, you write it yourself, or one LLM drafts it from what
you tell it, and you review it case by case; the readings' diffs and the drawing below come when
you add them.
Its header says which lifecycle it is, where your answers are, and that the reviewed merge
ratifies it (`docs/reference/records.md`, "The spine's header"). The format is in
`docs/reference/spine-format.md`.

- **An LLM** writes it from the answers, gets `spine check` to pass, and shows you `spine diff`
  of the spine against each reading (prompt [D](#d-the-spine)). Those diffs report findings, and
  exit 1: each one should be a case one of your answers decided. It also writes
  `spec/<machine>/drawing.yaml`, where each state sits in the spine's drawing
  (`docs/reference/drawing-layout.md`), and draws `spec/<machine>/drawing.svg` with `spine draw`
  until it gives no warnings.
- **You** review that case-by-case diff and the drawing, and merge the spine with its drawing.
  The merge is the ratification.
- **Why the drawing:** the YAML shows one rule at a time; the drawing shows the machine, its moves
  as arrows and every other rule in a table, each rule once. It is made from the spine, so it
  can't say something else: `./verify` fails while the committed drawing is not what `spine draw`
  makes. Without a `drawing.yaml`, `./verify` skips the step.

## 7. Behaviors, if you want them

Add them when the spine gets hard to review by reading it.

Runs you agree on, one YAML file each: `spec/<machine>/behaviors/valid/` must be allowed and end
where they say, `invalid/` must be refused. `./verify` replays them against the spine, so a later
change to the spine that breaks one shows. The format is in `docs/reference/spine-format.md`,
"Steps, examples and behaviors".

- **An LLM** drafts them from the chapter's scenarios, without the code (prompt
  [E](#e-behaviors)).
- **You** review them.

## 8. The adapter

The adapter is how `./verify` drives your code. It is a program that speaks JSON lines on stdin
and stdout (the tool contract, "The adapter protocol"): to `new` it starts a fresh instance, to
`apply` it turns one spine event into calls on the code and says `ok` or `rejected`, and to
`observe` it names the spine state the code is in. When the spine declares outputs, its answer to
`apply` also lists what the step sent to other systems, by the names the spine declares.
`conformance/adapter_<machine>.cmd` holds the one line that starts it.

- **In Python** it is a file with three functions, `new()`, `apply()` and `observe()`, and a
  fourth, `outputs()`, when the spine declares outputs, served by the toolkit's shim:
  `env PYTHONPATH=src adapter_shim.py conformance/adapter_<machine>.py`, as `examples/notes/`
  does. Python writes `__pycache__/` folders beside the files it runs: add `__pycache__/` to your
  `.gitignore`.
- **In any other language** it is a program speaking the protocol itself, as
  `examples/elixir_job/conformance/adapter_job.exs` does.

What it must do, because `conform`'s guarantee rests on it (`docs/design.md`, "What conform
guarantees"):

- **Only translate.** It never decides whether an action is allowed; the code does, and the
  adapter reports what the code did.
- **Observe the truth.** `observe` names the state from the code's real data, not from what the
  adapter remembers, and `outputs` reports what the code really sent: a call caught on its way
  out, an outbox compared before and after. What the adapter can't see, `conform` can't check.
- **Start afresh.** `new` starts from nothing every time, and the code must be deterministic: the
  same events give the same results.
- **State its contract.** Its header says what `src/` must offer it, the whole contract between
  the oracle and the code, as the examples' adapters do.

- **An LLM** writes it from the code and the spine, in a session that is not the builder's
  (prompt [F](#f-the-adapter)).
- **You** check that it only translates, and review it like the spine: it is part of the oracle.

**The margin.** Conform reaches each state by a shortest path, then tries every sequence of up to
the margin plus one further steps. The margin is 1, unless `conformance/margin_<machine>` holds
another whole number. Code that keeps state the adapter can't see, such as a counter, can go
wrong only after a longer run, which a larger margin reaches, at a cost that grows exponentially
with it (`docs/adr/0008-conform-margin.md`). The file is part of the oracle, kept from the
builder with the adapter (step 11), and every run of the machine's conform uses it, the mutants'
too.

**When existing code disagrees with the spine,** `./verify` reports each case where it does. Each
is a change the spine makes that isn't built yet, or a defect in the code. A divergence can also
mean that the code's result depends on something no state records, such as an earlier event;
then either the code is wrong or the spine lacks a state, and that decision is yours. A spine that
lacks a state changes through its chapter (step 13).

Until a build fixes them, `./verify` fails on your main branch, unless you record them. Without a
record, write the checks first (step 9), then have the builder fix the code (step 12), and only
then add mutants (step 10) and turn on the gates (step 11): mutants can't run while the code fails
the oracle, and a gate would block your own oracle changes.

**A record** is `spec/<machine>/conform.expected`: the error lines of one conform run, which
`./verify` then holds the code to (the tool contract, `./verify`). It passes while the code gives
exactly those lines and fails on a new one or on one that no longer occurs, so you can add mutants
and turn on the gates before the build. Make it from a run at the machine's margin, with the
toolkit's folder first on `PATH`, as `./verify` runs it:

```sh
PATH="$PWD/.verifier-kit:$PATH" .verifier-kit/bin/spine conform spec/<machine>/spine.yaml \
  --adapter-cmd "$(cat conformance/adapter_<machine>.cmd)" --margin <K> | grep '^error'
```

After each `diverges` line, add a line that says what it is: `# change, <where it is decided>`, or
`# defect, <tracker item>`. A case conform couldn't try names the divergence that blocks it and
needs no line of its own; it is tried once the code no longer diverges there. Keep the facts of the
run beside it in `spec/<machine>/conform.md` (`docs/reference/records.md`, "A conform run kept
before building"). Both are under `spec/`, which the builder may not change. A build un-pends the
lines it is to fix (step 12), and you remove both files once conform passes.

**Choosing the margin.** A record shows the lowest margin that finds what a deeper run finds:

1. Make the record from one deep run, such as `--margin 4`.
2. Set `conformance/margin_<machine>` to 1 and run `./verify`. A `not-reproduced` line is a
   divergence that margin misses.
3. Raise the margin until `./verify` passes. The lowest margin that passes finds everything the
   deep run found, at the least cost.

Run it again before calling a machine done. If a lower margin reaches a divergence by another
path, the same case shows as two lines, one `not-recorded` and one `not-reproduced`. `conform.md`
records the deep run and the margin chosen.

## 9. Content checks

The spine sees states, permissions and, when it declares outputs, what each step sends; content
checks cover what it can't, such as text, totals, formats and where a mail goes. Add them when
any of that matters, or when two parties act at once. Without `checks/run.cmd`, `./verify` skips
them and says that data, counts and timing go unchecked.
`checks/run.cmd` holds the line that runs them. It must fail when no check ran; in Python that is
`env PYTHONPATH=src run_checks.py checks`, over `test_*.py` files in
`checks/<machine>/`. Each check cites the cell it depends on, `# covers: <state>/<event>@<hash>`,
with the hash from `.verifier-kit/bin/spine hash spec/<machine>/spine.yaml`; when that cell
changes, `./verify` reports the check as stale (`docs/reference/spine-format.md`, "Citing a
cell").

The spine says nothing about events after a terminal state, so neither `conform` nor the
behaviors check what the code does then. A rule such as "a closed ticket takes no replies"
needs a content check.

- **An LLM** writes them from the chapter, reading the code only for the names it must call, and
  shows that each one fails while the code doesn't yet do what it checks, or names the mutant
  that will show it (prompt [G](#g-content-checks)).
- **You** review them.
- **Why:** a check written from the code repeats what the code does and can't fail for the right
  reason (principle 3); a check that never fails proves nothing (principle 6).

## 10. Mutants

Add mutants when you want to know that the oracle catches planted bugs, and that the adapter
hides none; `./verify --full` requires them.

`mutation/mutants.yaml` lists planted bugs: each a name, a file under `src/`, text that occurs
exactly once in it, and what replaces it (the tool contract, `./verify`). `./verify --full` makes
each one in a copy and requires the oracle to catch it, once `./verify` passes on the code as it
is. A mutant that survives is a gap in the oracle.

- **An LLM** writes them from the code, one for each rule worth breaking, runs
  `./verify --full`, and reports any that survive (prompt [H](#h-mutants)).
- **You** review them, and decide what a surviving mutant means: a missing check, or a rule the
  spine doesn't hold.

## 11. The gates

`./verify`'s verdict means something when two things hold: it passed on the exact code you keep,
and you saw every change to the oracle (`spec/`, `conformance/`, `checks/`, `mutation/`, `verify`
and `.verifier-kit/`) since you last approved it. How you make sure depends on how you work:

| How you work | `./verify` passed on the code you keep | You saw every change to the oracle |
|---|---|---|
| a team, with pull requests and CI | CI as a required check on a protected branch | your review of the oracle's files, `policy.yaml` and the CI files in each pull request; CODEOWNERS when others can merge |
| alone, on branches | `./verify --full` before you merge a branch into main | `git diff main...<branch> -- spec conformance checks mutation verify .verifier-kit` is empty, or your own work |
| alone on main, with an agent building in your working tree | the Stop hook whenever the agent finishes, and the git hook before each commit | `git diff HEAD -- spec conformance checks mutation verify .verifier-kit` is empty, or your own work, before you commit |

The files below make this cheaper; none of them replaces your look at the diff. A branch can
change its own checks: CI runs the branch's own `./verify`, `policy.yaml` and workflow, and the
deny rules cover the agent's file tools, not its shell.

Copy what you use from the toolkit's `integrations/`, at the release you installed, from
`https://raw.githubusercontent.com/23min/verifier-kit/v0.6.0/integrations/<path>`. Each file's
header says how to use it:

- **CI:** `integrations/ci/github-actions.yml` as `.github/workflows/verify.yml`, or
  `integrations/ci/gitlab-ci.yml` as `.gitlab-ci.yml`. It runs `./verify --full` and the path
  guard on pull requests. Set up the languages your pieces need where its comment says.
- **Claude Code:** `integrations/claude-code/hooks/stop-verify.sh` at that same path, and
  `integrations/claude-code/settings.json` as `.claude/settings.json`: deny rules keep the
  agent's file tools out of the oracle, and a Stop hook runs `./verify` whenever the builder
  tries to finish.
- **Git:** `integrations/git-hooks/pre-commit` at that same path, turned on with
  `git config core.hooksPath integrations/git-hooks`, for fast checks before each commit.
- **Review, when others can merge:** `integrations/CODEOWNERS` as `.github/CODEOWNERS` on
  GitHub, or at the root on GitLab, so that the oracle's owners must approve every change to it.
- **The path guard:** a `policy.yaml` at the root maps branch names to roles and each role to the
  paths it may change (the tool contract, "The policy file"). For example:

  ```yaml
  branches:
    "build/*": builder
    "*": person
  roles:
    builder:
      allow: ["src/*", "pyproject.toml", "uv.lock"]   # the code, and your manifest and lock file
      deny: ["spec/*", "checks/*", "conformance/*", "mutation/*", ".verifier-kit/*", "verify",
             "policy.yaml", "integrations/*", ".claude/*", ".github/*"]
    person:
      allow: ["*"]
  ```

  The builder changes the manifest and lock file as it changes `src/`: the packages the code
  uses are part of the code, and the oracle judges what the code does. When the spine is about
  a library rather than your own code, as oban_job's is about Oban, the library's pin is yours:
  leave the two files out of the builder's `allow`, and out of prompt I and the Stop hook's
  message.

Files copied from those links lose their execute bit: run `chmod +x` on both hook scripts, and
commit them that way.

- **An LLM** copies the files and writes `policy.yaml`, and `CODEOWNERS` if you use one, for
  your layout.
- **You** choose your row of the table. With pull requests, you make CI a required check on a
  protected branch and let the builder push only to `build/*` branches: the path guard trusts the
  branch name.
- **Why:** the hooks and the guard make failures cheap to fix early, and each can be bypassed
  (`docs/design.md`, "Gates"); what protects the oracle is your look at its files before a
  change lands.

**When the builder is a person,** the gates are CI as a required check and the git hook, or the
checks in the table when you work alone; the Claude Code files aren't needed. The path guard applies when people build on `build/*`
branches too: a pull request from such a branch that changes the oracle then fails CI, so that
each oracle change gets its own review. For people it is a convention, since anyone can name a
branch; a review of the oracle's files is what catches a change to it.

## 12. Build

The builder works on a `build/*` branch, made for it, and changes `src/` and the packages it
uses until `./verify` passes. It can read the oracle but not change it. When it tries to finish,
the Stop hook runs `./verify` and sends it back with the failing lines; after five attempts
(`VERIFY_MAX_ATTEMPTS`) it stops for you. CI runs `./verify --full` on its pull request.

- **An LLM**, the builder, does the work (prompt [I](#i-the-builder)).
- **You** make its branch, take over when the Stop hook gives up, and merge when CI passes, or,
  working alone, when step 11's checks pass. A
  mutant that survives on the builder's pull request is a gap in the oracle, not in the code:
  close it on a branch of your own (steps 9 and 10), and the builder's branch picks it up.
- **After the merge,** add mutants for the rules the code now enforces (step 10).

**When a machine has a record** (step 8), a build first un-pends what it is to fix. At its start,
you delete from `conform.expected` the lines it is to make go away, with the `untried-case` lines
they block, on the branch the build merges into, such as an epic's; the builder works until
`./verify` passes there. Every other line stays, on every machine, so a build that touches code
behind several machines is checked against all of them. The cases those lines blocked are tried
once the code gets there, and must conform too. Without such a branch, delete the lines on main,
which then fails on exactly those lines until the build merges. When a fix changes the path by
which conform reaches a recorded case, its line changes and shows twice, `not-recorded` and
`not-reproduced`: make the record again.

**When the builder is a person,** they work on a branch of their own and change `src/` until
`./verify` passes. The git hook runs the fast checks before each commit, and CI runs
`./verify --full` on the pull request. A case where the code disagrees with the spine is a bug in
the code, or a question about the oracle for its owners, and never a reason to change a check in
the same pull request.

## 13. When the chapter changes

With a chapter (step 3); on the short path, change the spine itself and review it as in step 6.

1. Change the chapter with the spec partner (step 3).
2. Have two new readings made (step 4).
3. Compare each with the ratified spine, to see what the edit means, and answer the questions
   (step 5):
   `.verifier-kit/bin/spine diff spec/<machine>/readings/reading-a.yaml spec/<machine>/spine.yaml`.
4. Ratify the changed spine (step 6). `./verify` reports the drawing as stale until `spine draw`
   writes it again; the layout changes only when a new state needs a place or a label is in the
   way.
5. `./verify` now reports every check that cites a changed cell as stale: rewrite or re-cite them
   with the new hashes (step 9), and add mutants for new rules (step 10).
6. Build (step 12).

## Prompts

Each prompt starts one LLM session for one role. Replace `<machine>` with your machine's name.
A session that needs the format or the protocol reads it from GitHub, at the release you
installed (`.verifier-kit/VERSION` names it), for example:

- the spine format:
  `https://raw.githubusercontent.com/23min/verifier-kit/v0.6.0/docs/reference/spine-format.md`
- the tool contract:
  `https://raw.githubusercontent.com/23min/verifier-kit/v0.6.0/docs/reference/tool-contract.md`
- the drawing layout, in releases from v0.2.0, the first that has `spine draw`:
  `https://raw.githubusercontent.com/23min/verifier-kit/v0.6.0/docs/reference/drawing-layout.md`
- the records' definitions, in releases from v0.4.0, the first that has them:
  `https://raw.githubusercontent.com/23min/verifier-kit/v0.6.0/docs/reference/records.md`

The readers (step 4) use the examples' prompt instead.

### A. Finding a lifecycle

```text
Read this codebase and list up to five lifecycles that verifier-kit could check: each a thing
with a few named states, events that move it between them, and at most a few variables with
small sets of values, such as a role. For each, give its states, events and variables, the case
count (non-terminal states times events times value combinations), where in the code it lives,
and each event whose result depends on more than the state and variables, with what else it
depends on. Change nothing.
```

### B. The spec partner

```text
You are my spec partner for one lifecycle, <machine>. Help me write spec/<machine>/chapter.md:
what it must do, in plain prose, with these sections: 1. Glossary (every state, event and
variable with its values, and every output, something a step sends to another system; the rest
of the chapter uses only these names), 2. the process,
3. What must hold, 4. Scenarios, 5. Assumptions, 6. Not covered, 7. What the lifecycle does not
show. A section with nothing to say says "None." Ask me what you need. Where I haven't decided
something, write it in the section it belongs to, marked "Open question:"; never fill a gap from
what such systems usually do. For each state and event, check whether the result can depend on
anything the states and variables don't name, such as an earlier event, the time or another
object; where it can, mark it "Open question:". You may read the code for its vocabulary, but
the chapter says what should happen, and where the code seems to do otherwise, ask me.
```

### B1. The docs reader

```text
You are the docs reader for one lifecycle, <machine>, in an audit of what this project says it
should do. Its names, from step 2:

<its states, events and variables with their values, and its outputs, if any>

Read the project's docs, specs, ADRs and recorded decisions: <where they are>. Don't read the
code, its tests or the git history. Write spec/<machine>/audit/docs.md with four sections:
1. Claims: a table with one row per claim a source makes about the lifecycle: its id (C1, C2 and
   so on), the case (a state, an event, and the variables' values, or "any"), what the source
   says happens (moves to a state, stays, or is refused, and what it sends, if it says), the
   source and where in it (a file and section, or an ADR's number), its date if it has one, and
   the sentence quoted.
2. Conflicts: each case on which two claims disagree, with both rows. Don't say which is right.
3. Not covered: each state and event no claim covers.
4. Names that don't fit: each state, event or value a source uses that isn't in the list, and
   where.
Report what the sources say, not what such systems usually do; where a source is unclear, quote
it and say so. Change nothing else.
```

### B2. The history reader

```text
You are the history reader for one lifecycle, <machine>, in an audit of what has happened to it.
Its names, from step 2:

<the same list the docs reader was given>

Read what happened: every commit that touches the files where the lifecycle lives (<paths>),
since <tag or date> if I give one, the issues and pull requests those commits cite, and the code
as it is now. You may run the code, in a REPL or through the project's tests, to see what it
does. Don't read the docs, specs or ADRs as they stand. Write spec/<machine>/audit/history.md
with six sections:
1. Claims: a table with one row per thing the history or the code shows about a case: its id
   (H1, H2 and so on), the case (a state, an event, and the variables' values, or "any"), what
   happens (moves to a state, stays, or is refused, and what it sends), the source (a commit's
   hash and subject, an issue or pull request's number, the code's file and function, or the
   command you ran and what it printed), its date, and the line quoted.
2. Changes: each case whose behavior changed over time, oldest first, with each change's commit.
   A change that was later undone is its own entry.
3. Conflicts: each case on which two claims disagree and neither is a later change to the other,
   such as the code against an issue's decision, or a decision no commit carried out. Don't say
   which is right.
4. Not covered: each state and event no claim covers.
5. Names that don't fit: each state, event or value the history or the code uses that isn't in
   the list, and where.
6. Results that depend on more: each case whose result depends on something the list doesn't
   name, such as an earlier event, and what shows it: the commands you ran and what each
   printed, or a commit.
The code shows what was built, not what is right: report it as one source among the others.
Change nothing else.
```

### B3. The spec partner, after an audit

```text
You are my spec partner for one lifecycle, <machine>. Below are spec/<machine>/audit/docs.md
and, if there is one, spec/<machine>/audit/history.md: two readers' tables, of what this
project's sources say should be true and of what happened. Neither reader saw the other's.
Line them up case by case, and number the questions: each conflict either table reports, each
case on which the two disagree, each case neither covers, each name that doesn't fit, and each
result history.md says depends on more than the names. The last question asks whether the
claims no other question settles stand, and lists them. Ask me one at a time. For each, give
every source's answer with where it says so and its date, say what each answer would mean, and
pick none; I may answer with something no source says. Record each answer in
spec/<machine>/audit/decisions.md, as the records' definitions say for the audit's decisions.
For each answer that makes a doc wrong, draft one item for my tracker, listing those docs and
quoting the answer, unless an item already covers them or I say the doc stays; when I have
filed it, cite it there. Then help me write spec/<machine>/chapter.md from the tables and my
answers, as prompt B says. For each state and event, check whether the result can depend on
anything the states and variables don't name; where it can, mark it "Open question:".
```

### C. The questions

```text
Below are spec/<machine>/chapter.md, the output of spine diff between two readings of it, and
the output of spine check on each reading. Number the questions: each difference spine diff
reports, and each case spine check reports undecided. For each: say in one line what each
reading decides, using its witness, or that it decides nothing. If the chapter implies an
answer, suggest it and quote the sentence that implies it. If the chapter is silent, list the
possible answers and what each would mean, and pick none. Don't read the code, and don't answer
for me.
```

### D. The spine

```text
Write spec/<machine>/spine.yaml from spec/<machine>/readings/reading-a.yaml and my answers below,
one per question. Change only the cases my answers decide. Head it as the records' definitions
say for the spine's header; my answers are recorded in <where>. Run .verifier-kit/bin/spine
check on it until it reports no errors, then show me .verifier-kit/bin/spine diff of the spine
against each reading. Then write or update spec/<machine>/drawing.yaml, where each state sits in
the drawing (the drawing layout format), and run .verifier-kit/bin/spine draw
spec/<machine>/spine.yaml spec/<machine>/drawing.yaml > spec/<machine>/drawing.svg, moving
states and labels until it gives no warnings. Don't read the code.
```

### E. Behaviors

```text
From the Scenarios in spec/<machine>/chapter.md, write one behavior file for each scenario under
spec/<machine>/behaviors/: valid/ for runs the chapter allows, invalid/ for runs it forbids, in
the format the spine format's "Steps, examples and behaviors" gives. Don't read the code. Run
./verify and change only your own files until its behaviors step passes.
```

### F. The adapter

```text
Write the adapter for spec/<machine>/spine.yaml: conformance/adapter_<machine>.cmd, one line that
starts a program speaking the adapter protocol (the tool contract, "The adapter protocol"), and
that program. It turns each spine event into calls on the code in src/, says ok or rejected from
what the code did, and names the spine state from the code's real data. It never decides whether
an action is allowed. new() starts from nothing every time. Its header states what src/ must
offer it. Read src/, but don't change it. Run ./verify, fix only the adapter until what fails is
a real disagreement between the code and the spine, and report those.
```

### G. Content checks

```text
Write content checks for what spec/<machine>/spine.yaml can't see, such as text, values and
formats, and what the code does after a terminal state, from spec/<machine>/chapter.md:
checks/<machine>/, and checks/run.cmd, one line that runs them and fails when none ran. Each
check cites the cell it depends on with a comment, covers: <state>/<event>@<hash>, the hash from
.verifier-kit/bin/spine hash spec/<machine>/spine.yaml. Write them from the chapter; read src/
only for the names you must call. For each check, show that it fails while the code doesn't do
what it checks, or name the mutant that will show it. Don't change src/.
```

### H. Mutants

```text
Write mutation/mutants.yaml: for each rule in spec/<machine>/spine.yaml that the code enforces,
and for each content check, one mutant that breaks it: a name, a file under src/, text that
occurs exactly once in that file, and what replaces it. Run ./verify --full and report each
mutant that survives. Don't change anything else.
```

### I. The builder

```text
<the task>. You are on the branch build/<task>; change only src/, and the manifest and lock
file when you need a package. ./verify decides when you are done: when you try to finish, it
runs and sends you back with what fails. The spec, the checks, the adapter, the mutants and the
toolkit are fixed. If the spec looks wrong, stop and say so instead of working around it. A
not-reproduced line is a recorded case the code no longer gives, which is for the owner of the
record: stop and report it.
```
