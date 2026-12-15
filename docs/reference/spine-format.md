# Spine format

A spine is one state machine for one feature: which states exist, which events can happen,
and what each event does in each state for each combination of variable values, including, when
the spine declares outputs, what the step sends to another system. It covers lifecycle,
permissions and outputs only. Computations, content and timing belong in other views (see
`docs/design.md`). Changing this format needs an issue and the owner's approval first.

## File

`spec/<machine>/spine.yaml`. Top-level keys, and nothing else:

| Key | Required | Holds |
|---|---|---|
| `machine` | yes | the machine's name |
| `section` | no | the chapter section it was ratified from |
| `vars` | no | each variable mapped to a short, finite list of values, each listed once (a repeat is a `listed-twice`) |
| `states` | yes | each state mapped to `{kind: fact|policy|design, terminal: true}`, both optional, or `{}` |
| `initial` | yes | the starting state |
| `events` | yes | the list of event names, each listed once (a repeat is a `listed-twice`) |
| `outputs` | no | the list of output names, each listed once (a repeat is a `listed-twice`); see "Outputs" |
| `rules` | yes | the list of rules |

A spine has no other key. Sample runs go in behavior files, below; a spine's own worked
examples, `examples:`, were removed in #148 and are an `unknown-key`.

```yaml
machine: book
section: lending-one-book
vars:
  who: [member, librarian, visitor]
states:
  on_shelf: {kind: policy}
  on_loan:  {kind: policy}
  held:     {kind: design}
  lost:     {kind: fact, terminal: true}
initial: on_shelf
events: [lend, renew, return, hold, write_off]
rules:
  - {from: on_shelf, event: lend, when: "who == 'member'", to: on_loan}
  - {from: on_shelf, event: lend, when: "who != 'member'", reject: true}
  - {from: on_loan, event: renew, when: "who != 'visitor'", stay: true}
  - {from: on_shelf, event: return, reject: true}
  - {from: on_loan, event: hold, when: "who == 'librarian'", ignore: true}
```

## State kinds

A state's `kind` is optional (#148). It labels how costly a change to the state should be, for
the people who review one; only the drawing uses it, as the state's fill, and `check`, `hash`,
`diff` and `conform` ignore it.

- **fact:** records something irreversible in the world (a book written off as lost). Changes
  should be rare and need a decision.
- **policy:** a business choice, expected to change, with a decision behind each change.
- **design:** an implementation choice; it may change freely while facts and policy hold.

## Rules

Each rule has `from`, `event`, an optional `when` and exactly one outcome; in a spine that
declares outputs, a rule that moves or stays also says what it sends (see "Outputs"):

| Outcome | Meaning |
|---|---|
| `to: <state>` | the event is allowed and moves to that state |
| `stay: true` | allowed, same state |
| `ignore: true` | accepted as a no-op, not an error |
| `reject: true` | refused |

For every non-terminal state, every event and every combination of variable values, exactly
one rule must match. `check` reports `undecided-cell`, `missing-case` and `overlap` otherwise.

`conform` can't tell `stay` from `ignore`: both answer ok and leave the state as it was, and a
`stay` that sends nothing looks the same as an `ignore` (#148). The difference is for the people
reading the spine. `stay` says something happens that the state doesn't show, such as an edit to
a note's text; `ignore` says nothing happens, such as restoring a note that is already active. A
content check can test it.

## Conditions

`when` is a condition over the declared variables, whose values are all text:

- `==` and `!=` compare a variable or a text with a variable or a text: `who == 'member'`,
  `borrower != owner`.
- `in` and `not in` have a variable or a text on the left. On the right is a list of one or more
  texts, `who in ['member', 'librarian']`, or a variable or a text, which tests for a substring:
  `'lib' in who`.
- `not`, `and` and `or` join comparisons, `not` binding tightest and `or` loosest; parentheses
  group them.
- A text is in single or double quotes and holds any character but its own quote and a
  backslash. A variable is named as declared, in letters, marks, digits and `_`, starting with a
  letter or `_`; `and`, `or`, `not` and `in` are not names.
- Spaces, tabs and line breaks may go before, between and after the parts.

Anything else, such as a number, a variable alone, a list beside `==` or an undeclared name, is
a `bad-condition`. Numeric rules ("over 1,000") are split into named ranges at the thresholds the
chapter gives, so the cases stay enumerable.

## Outputs

An output is something a step sends to another system: a commit, a push, a mail, a published
event. A spine that declares `outputs:`, a list of names, says on every rule that moves or stays
what its step sends: `outputs: [<output>]`, or `outputs: []` for nothing. Only the name is
written; what is sent, such as which address or which files, belongs to content checks. The
answer to the caller is the outcome, not an output.

```yaml
outputs: [send_notice]
rules:
  - {from: on_shelf, event: lend, when: "who == 'member'", to: on_loan, outputs: []}
  - {from: on_loan, event: renew, when: "who != 'visitor'", stay: true, outputs: [send_notice]}
  - {from: on_shelf, event: lend, when: "who != 'member'", reject: true}
```

- A rule sends at most one output; a list of more is a `spec-shape`. A step that sends two
  things usually hides a state between them.
- In a spine that declares `outputs:`, a rule that moves or stays without `outputs` is a
  `missing-key`, and an output the list doesn't name is an `unknown-output` from `check`.
- An `ignore` or `reject` sends nothing, so its rule has no `outputs`; nor has any rule of a
  spine that declares no outputs. Either is an `unknown-key`.
- What a step sends is part of its outcome: two rules that match the same case and move alike
  but send differently are an `overlap`, and `diff` compares what each case sends.

`spine conform` compares what each step of the code sends, as the adapter reports it, with what
the rule says (`tool-contract.md`, "The adapter protocol"). A spine without `outputs:` says
nothing about what its steps send.

## Text only

Every key, and every name and value the format defines, is text: the machine and section,
state names, events, outputs, `initial`, a rule's `from`, `event`, `to`, `when` and outputs,
variable names and values, and in behavior files `expect` and each
step. Steps pass values as text, so a number could never match one. Quote anything YAML would
read as something else: `"yes"`, `"no"`, `"on"`, `"off"`, `"012"`, `"1.5"`, `"2026-10-14"`,
`"null"`. A key read as true or false is a `yaml-boolean-key` and such a value a
`yaml-boolean-value`; any other key that isn't text is an `unknown-key`, and any other value a
`spec-shape`.

That is the reading of plain words that YAML 1.1 readers share, so a spine means the same
whatever YAML a tool reads it with:

- `yes`, `no`, `on`, `off`, `true` and `false`, in lower case, with a capital or in capitals,
  are true or false;
- `null`, `Null`, `NULL`, `~` and nothing are null;
- numbers, such as `12`, `-1`, `012`, `0x1F`, `1_000`, `1.5`, `.inf` and `1:20`, dates and times,
  such as `2026-10-14` and `2026-10-14 12:00:00`, and the keys `<<` and `=` are none of these,
  and not text either.

Quoted words, and words tagged `!!str`, are text. A value with any other explicit tag, `!`
included, is not text, except `!!seq` on a list and `!!map` on a mapping. `terminal` is `true`
or `false`, and a missing or null `vars`, or state details, is an empty mapping. YAML that
`spine` can't read, such as a `%YAML 1.2` or unknown directive, or a `\/` escape, makes the
file `spec-unreadable`.

A file is UTF-8 text. An escape for a surrogate, U+D800 to U+DFFF, such as `"\ud800"` or the
JSON-style pair `"\ud83d\ude00"`, isn't a character: the file is `spec-unreadable`. Write the
character itself, or `\U` and its eight hex digits.

Each mapping gives a key once. A key given twice, such as `who` twice under `vars`, makes the
file `spec-unreadable`, and the finding names the key and its lines.

## Steps and behaviors

A step is `"<event> <var>=<value> ..."`, for example `"renew who=visitor"`. It names a
declared event and gives every declared variable exactly once, with one of that variable's
values, and no other variable, so it names one whole case; anything else is a `bad-step`.
`steps` is always a list of steps, possibly empty. Every name in a behavior must be
declared, so a misspelling is reported rather than refused, which in `invalid/` would pass.

**Behavior files** live in `spec/<machine>/behaviors/valid/` and `.../invalid/`, one YAML file
each: a mapping with `steps` and an optional `expect`, and nothing else. `expect` is a
declared state, the end state, or else a `bad-value`. Files in
`valid/` must be allowed and end as expected. Files in `invalid/` must not be: some step is
refused or undecided, or the run ends somewhere other than `expect`.

## Readings

Unratified interpretations of a chapter, `spec/<machine>/readings/*.yaml`, use the same format.
`spine diff` compares two of them, or a reading against the ratified spine.

## Citing a cell, or the whole spine

A content check states which cell it depends on, anywhere in the file:

```python
# covers: on_loan/renew@3f2a9c41d07e
```

`spine hash <spec>` prints the current hash of every cell. When the rules for a cell change,
what they send included, its hash changes and `spine stale` reports every check that cites the
old one.

A check that depends on the whole machine rather than on single cells, such as one that
explores every interleaving, cites the spine instead (#59):

```python
# covers: spine@23fc1b40ab2e
```

That hash covers what the machine does: the states and which are terminal, `initial`, the
events, the outputs when the spine declares them, the variables and their values, and the rules,
with what each sends. The machine's name, its section, a state's kind,
comments and the order anything is written in leave it alone. `spine hash` prints it first, as
`spine@<hash>`. When it changes, `spine stale` reports every check that cites the old one; while
it is current, `stale` counts every transition as cited.

A citation is written exactly so, on one line: `covers:`, optional spaces, the cell or `spine`,
`@`, and the hash in lowercase hex, as `spine hash` prints it. Text on one line that is meant as
one but isn't, which is the word `cover` or `covers` in any case, an optional colon, at most one
word, then `@`, with spaces allowed between them, is reported as `bad-citation` with its file and
line (#64): `covers on_loan/renew@3f2a9c41d07e` without its colon, a space before `@`, or a hash
in capitals would otherwise tie the check to nothing. Text with no `@` on the line, such as
`this test covers: edge cases`, is left alone, and so is a longer word, such as `coverage` or
`recovers`.
