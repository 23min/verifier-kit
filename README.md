# verifier-kit

Check your code against a state machine you own. LLMs draft the machine from a description of a
feature, or from an existing system's docs, and you answer their questions. `./verify` then tries
every case against the real code, from your git hook and CI. A coding agent that writes the code
can't change the machine.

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

You start with a few paragraphs of prose about the feature. Two different LLMs each turn the prose
into a spine, and every disagreement comes back to you as a question, with a run that shows it.
For the notes service, your answers would be like these: only published notes go to the trash,
and only the owner restores or purges a note. `spine check` then confirms that every case has
exactly one rule. All of this comes before the first line of code.

`spine conform` drives your code through a small adapter and tries every case of the spine,
starting from a shortest path to each state. This is the classic method for testing state
machines (Chow, 1978), with a written guarantee and known limits. A case it couldn't try counts as
an error. Against models of a TLS server, an MQTT broker and a bank card, with planted faults, it
caught every fault within its guarantee and raised no false alarm
([benchmarks](docs/benchmarks.md)).

Content checks cover what a state machine can't see, such as text and totals. `./verify --full`
plants bugs in a copy of the code and fails if any of them goes unnoticed. Each check also cites
the rule it depends on, and a change to that rule marks the check as stale.

For an existing system, the guide starts with an audit. One LLM reads the docs, a second reads the
history and the code if you opt in, and each conflict among them becomes a question for you, with
your answer recorded in `decisions.md`.

The oracle stays yours. A required CI check runs `./verify` on every pull request, and CODEOWNERS
requires your approval for every change to the oracle. For a coding agent, deny rules keep its
file tools out of the oracle, and a hook runs `./verify` whenever the agent stops, sending back
any failure.

The adapter speaks JSON lines, so the code can be in any language; the examples are in Python and
Elixir. The checks make no network or model calls and give the same result every time. LLMs write
nearly all of the oracle, and [the guide](docs/guide.md) lists the parts that stay with you.
[The introduction](docs/introduction.md) explains each part in order.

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
