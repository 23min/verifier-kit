# Records

The guide (`docs/guide.md`) has you keep records on the way to a ratified spine: who made each
reading and from what, your answers, the audit's decisions, and where the spine came from. This
page defines each one, so that a person or a program can check a record against the definition
rather than against an earlier record. Where a program needs to find a field, the form is fixed;
everything else is free text.

No tool checks these records (#137). In this repo, `examples/conventions_test.go` checks the
examples' reading and spine headers against this page.

## A reading's header

The first comment lines of `spec/<machine>/readings/reading-a.yaml` and `reading-b.yaml`, read
as one line of text:

```yaml
# Reading A of the notes chapter, by claude-sonnet-5-5, 2026-10-25. Made from (git hash-object):
# chapter.md ddec45c1553d01e47dd065b49ab9a3813d4dc563, readings/prompt.md 8081d971e53a2f39ec5ebdbaf3ca9b3b31163aef,
# docs/reference/spine-format.md a37044e7abc004c196b58476de38010f83251e14. The reader was given the filled-in
# prompt as one file to read, because the tool layer rewrites escapes typed into a prompt. The reply below is
# unedited, apart from the Markdown code fence around it.
```

- `Reading A` or `Reading B`: the reader, matching the file's name.
- `of the <name> chapter`: any name for the chapter.
- `by <model>`: the model that made the reading. The two readings are by different models.
- The date the reading was made, as `YYYY-MM-DD`.
- `Made from (git hash-object):` and three hashes, each 40 lowercase hex digits: of the chapter,
  of `readings/prompt.md` before it was filled in, and of the spine format's text the reader was
  given.
- After the sentence, free text, such as how the reader was given its prompt.

A line may break anywhere between words.

The chapter's and the prompt's hashes name blobs in the project's git history. The chapter may
have changed since: each reading keeps citing the chapter it was made from (guide, step 5). The
third hash is of `docs/reference/spine-format.md` in the toolkit's release, which isn't in the
project's history, so it can be checked only against that release's file.

## The answers

Your answers to the questions the readings raise (guide, step 5), kept where the spine's header
can cite them: an issue, a commit message, or a file under `spec/<machine>/`. They have no fixed
form. Each answer is also written back into the chapter; whether it was, at the rule it settles,
is a judgment no program makes.

## The spine's header

The first comment lines of `spec/<machine>/spine.yaml`, read as one line of text:

```yaml
# The lifecycle of one note (chapter.md, section 2). Built on 2026-10-25 from readings/ and the
# owner's answers in #60: the spine as first ratified, which decides each of the 15 cases the
# readings disagree on. Its answers: only published notes can be trashed; only the owner restores
# and purges; viewers cannot edit. Ratified by the reviewed merge of this file.
```

- It starts with `The lifecycle of <what>`: which lifecycle it is.
- It says `from readings/ and the owner's answers in <where>`, or `From` at the start of a
  sentence. `<where>` is one or more places, each an issue (`#<n>`, or a link to it), a
  commit's hash, or a path from the repository's root starting with `spec/`, such as
  `spec/order/audit/decisions.md`.
- It ends with `Ratified by the reviewed merge of this file.`
- Anything between is free text, such as the date it was built and what it took from each
  reading.

A path and a commit can be checked in the repository; an issue only in its tracker. The sentence
names the ratification, which is the reviewed merge itself.

## The audit's decisions

`spec/<machine>/audit/decisions.md`, written by the spec partner after an audit (guide, step 3,
prompt B3). It holds a title and any introduction, then one section for each question, with
your answer:

```markdown
## Q2. Who may restore a trashed note

- **Date:** 2026-11-28.
- **Answer:** only the owner.
- **Cases:**
  - trashed/restore role=owner: to active
  - trashed/restore role=editor: reject
  - trashed/restore role=viewer: reject
- **Reason:** the commit that added the trash restricted it to the owner, and no issue since has
  asked for more.
- **Sources this makes wrong:**
  - `docs/help/trash.md`, "Anyone who can edit a note can restore it" (C4): corrected by #41
  - `docs/adr/0003-trash.md`, Decision (C9): stays, an accepted ADR, which is never rewritten
- **Claims settled:** C4, C9; H7.
```

- **The heading:** `## Q<n>. <title>`, where `<n>` is the number the spec partner gave the
  question, and the title is free.
- **The fields:** each a bullet that starts with its label in bold. These six are required:
  - `Date`: the day you answered, as `YYYY-MM-DD`.
  - `Answer`: what you decided.
  - `Cases`: what the answer decides in the lifecycle, one line each in a nested list:
    - a case, as `spine` prints one, `<state>/<event>` and then the variables' values, such as
      `trashed/restore role=editor`; a colon; and the outcome in the spine format's words,
      `to <state>`, `stay`, `ignore` or `reject`, followed by `, sends [<output>, …]` when the
      answer also decides what the step sends. A case without values stands for every
      combination of them.
    - a state, when the answer decides what it holds or shows: its name, a colon, and what,
      such as `trashed: the note is listed only in the trash`.

    When the answer decides neither, such as one about a name or about something outside the
    lifecycle, the field says `none` on its label's line.
  - `Reason`: why, with the sources it rests on.
  - `Sources this makes wrong`: `none`, or one source per line in a nested list: the source and
    where in it, its claim's id in parentheses, a colon, and what happens to it:
    - `corrected by <item>`: a tracker item that corrects it, one you filed or one that already
      covers it, possibly shared with other answers;
    - `stays, <why>`: it is left as it is, such as an accepted ADR or a dated draft;
    - `conform shows it`: for the code, which the builder changes (guide, step 12).
  - `Claims settled`: the ids of the claims the answer settles, `C<n>` from `docs.md` and
    `H<n>` from `history.md` as prompts B1 and B2 number them, alone or as ranges such as
    `C29–C34`; any other row of either file it settles, by section, such as "`docs.md` §2,
    conflict 6"; or `none`.

  Other fields may be added, each with a bold label, such as `Measured` for a run that shows a
  claim: what was run, where, what was expected and what was observed.

Every claim in `docs.md` and `history.md` is settled by at least one answer. Claims no question
raised are settled by the last question, which asks whether they stand (prompt B3).

What a program can check:

- the headings, with each question's number once;
- the six fields in each section, and the date's form;
- each case's and each state's names against the lifecycle's, and, once the spine is ratified,
  that it decides each case so: one it decides otherwise is an answer the chapter didn't carry,
  or a case a later change decided again. What a state holds or shows is in the chapter and the
  adapter, not in the spine's rules;
- that each source made wrong says what happens to it;
- that each claim id cited is in `docs.md` or `history.md`, and that each claim there is settled.

Not checkable: whether an answer is right, whether its reason holds, whether the chapter says
what it decided, and whether a tracker item exists, which only the tracker knows.
