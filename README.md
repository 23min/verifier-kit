# verifier-kit

Check your code against a state machine you own. You write the machine, or LLMs draft it from a
description of a feature or an existing system's docs and you answer their questions. `./verify`
then tries every case against the real code, locally, from your git hook or in CI. Whoever writes
the code, a person or a coding agent, a change to the machine passes your review.

## The problem

A test checks only the cases someone wrote down, and nothing shows you the missing ones.

Take the notes service in this repository. Its description says "Owners can move a note to the
trash. A trashed note can be restored." Can a draft go to the trash? Who may restore a note? Two
LLMs reading the description disagreed on 15 such cases. Until someone decides them, the code
follows its author's assumptions, and so do the author's tests. Writing tests first, as in TDD,
changes their timing, not their source.

Coverage counts executed lines, not decided cases. And after a refactoring, a test can still pass
while no longer catching its bug.

In an existing system, the docs, old issues and the code often disagree about the correct
behavior.

A coding agent makes all of this worse. It writes code and tests faster than any reviewer, and
when a test fails, it may change the test instead of the code (ImpossibleBench).

## How it works

You own the *oracle*: a description of what the system must do, precise enough for a program to
check. Its core is the *spine*, a small state machine for one feature, with exactly one rule for
every state, event and combination of values. The code belongs to the *builder*, a person or a
coding agent.

![How verifier-kit fits together. You write a chapter in prose; two readers, on different
models, each turn it into a spine; spine diff turns their disagreements into questions, and your
answers make the ratified spine. The builder, an agent or a person, changes only the code.
./verify, run by the git hook, CI and an agent's hook, checks the code against the spine through
the adapter, runs the content checks, and plants bugs to check that the oracle notices.](docs/introduction/1-how-it-fits.svg)

`spine check` confirms that the spine has exactly one rule for every case. `spine conform` then
drives your code through a small adapter and tries every case of the spine, starting from a
shortest path to each state. This is the classic method for testing state machines (Chow, 1978),
with a written guarantee and known limits. A case it couldn't try counts as an error. Against
models of a TLS server, an MQTT broker and a bank card, with planted faults, it caught every fault
within its guarantee and raised no false alarm ([benchmarks](docs/benchmarks.md)).

A spine, an adapter and `./verify` are a working oracle; [the guide](docs/guide.md) starts with
that short path. The rest is added when it's needed. When the feature is described in prose, two
different LLMs each turn the prose into a spine, and every disagreement comes back to you as a
question, with a run that shows it. For the notes service, your answers would be like these: only
published notes go to the trash, and only the owner restores or purges a note. For an existing
system, an audit first reads its docs and history, and each conflict becomes a question for you.
Content checks cover what a state machine can't see, such as text and totals, and
`./verify --full` plants bugs in a copy of the code and fails if any of them goes unnoticed.

The adapter speaks JSON lines, so the code can be in any language; the examples are in Python and
Elixir. The checks make no network or model calls and give the same result every time. LLMs can
write nearly all of the oracle, and [the guide](docs/guide.md) lists the parts that stay with you.
[The introduction](docs/introduction.md) explains each part in order.

## What you trust

The verdict rests on four things: the spine, which you reviewed; `spine check`; the adapter,
which only translates between the spine's events and the code, and which you review like the
spine; and `spine conform`. It means something when `./verify` passed on the exact code you keep
and you saw every change to the oracle since you last approved it. A team gets both from a
required CI check and a review of each pull request; working alone, you run `./verify --full`
before merging and look at the oracle's files in the diff. Hooks for a coding agent, a git hook
and a path guard catch mistakes early, but a branch can change its own checks, so it is your look
at the diff that protects the oracle ([the introduction](docs/introduction.md#11-what-you-trust)).

## How it compares

verifier-kit tests your real code, in any language, against a small model you own: it chooses
runs that reach every case, and says exactly what it can miss. A proof assistant such as Lean
proves more, for code written in or translated into its language, at far greater cost. A model
checker such as TLA+ explores a design exhaustively, and reaches code only through the runs it
happens to see. Property-based tests sample inputs where conform tries every case. Spec-driven
agent tools let the agent write, and change, the checks that judge it.

Use something else when your logic is mostly computation or content, where property-based tests
fit better, or when clients race each other, which needs a model checker or parallel
state-machine tests. [`docs/comparison.md`](docs/comparison.md) goes tool by tool, for readers
who know them.

## Quickstart

See it catch a bug in the notes example. It needs Go 1.27, Bash, `git` and `python3`.

```sh
git clone https://github.com/23min/verifier-kit && cd verifier-kit
./verify examples/notes          # passes: the code agrees with its oracle
cp examples/notes/demo/notes_app_as_written.py examples/notes/src/notes_app.py
./verify examples/notes          # fails: the first version's two bugs, each with the run that shows it
git checkout examples/notes/src  # put it back
```

The second run fails with lines such as:

```
FAIL  notes: code conforms to spine at margin 1
      error   diverges           draft/trash role=owner: after trash(role=owner): spine expects rejected in draft, code gave ok in trashed
```

In your own project, one line installs the toolkit, and [the guide](docs/guide.md) takes it from
there:

```sh
curl -fsSL https://raw.githubusercontent.com/23min/verifier-kit/main/install.sh | bash
```

The repo also opens in a devcontainer with everything installed;
[`.devcontainer/README.md`](.devcontainer/README.md) says what it mounts from your home.

## Documentation

- [Introduction](docs/introduction.md): what each part is, in order. Start here.
- [Guide](docs/guide.md): your own project, step by step, from installing to gated builds.
- [Examples](examples/README.md): four projects that use the toolkit.
- [Comparison](docs/comparison.md): verifier-kit beside proof assistants, model checkers,
  model-based and property-based testing, and spec-driven agent tools.
- [Reference](docs/reference/): the spine format, the tool contract and the drawing layout.
- [Design](docs/design.md), [architecture](docs/architecture.md),
  [decisions](docs/adr/) and [benchmarks](docs/benchmarks.md).

## Contributing

Ideas, questions and bug reports are welcome as issues. Please open one before a pull request:
I review when I can, and may decline changes that don't fit the design. verifier-kit is under
the [MIT license](LICENSE), so you are free to fork it.
