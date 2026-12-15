package verify

// What verify decides, without reading a file or starting a program: its arguments, the roots,
// each root's steps and what each step prints. verify.go reads the files and starts the
// programs these functions are given and planned (ADR 0007, decision 1).

import (
	"fmt"
	"path"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/23min/verifier-kit/tools/internal/finding"
	"github.com/23min/verifier-kit/tools/internal/shlex"
)

// options is what the arguments ask for.
type options struct {
	help bool
	full bool
	root string // the ROOT given, or empty
}

// parseArgs reads the arguments in order; the first --help wins over the ones after it. An
// error is a misuse.
func parseArgs(args []string) (options, error) {
	var o options
	for _, a := range args {
		switch {
		case a == "--full":
			o.full = true
		case a == "-h" || a == "--help":
			return options{help: true}, nil
		case strings.HasPrefix(a, "-"):
			return o, fmt.Errorf("unknown argument %s", a)
		case o.root != "":
			return o, fmt.Errorf("only one ROOT, got %s and %s", o.root, a)
		default:
			o.root = a
		}
	}
	return o, nil
}

// prefix is what goes in front of spec/, checks/ ... for the root at abs: nothing for the folder
// ./verify is in, here, a relative path for a folder inside it, the absolute path otherwise.
func prefix(abs, here string) string {
	switch rel, inside := strings.CutPrefix(abs, here+"/"); {
	case abs == here:
		return ""
	case inside:
		return rel + "/"
	default:
		return abs + "/"
	}
}

// roots are the prefixes of the roots to check when no ROOT is given: the folder ./verify is in
// when it has spec/ or no examples, otherwise every examples/<name>/ in the order given.
func roots(hasSpec bool, examples []string) []string {
	if hasSpec || len(examples) == 0 {
		return []string{""}
	}
	out := make([]string, len(examples))
	for i, name := range examples {
		out[i] = "examples/" + name + "/"
	}
	return out
}

// pieceFile is a piece's file as read, a .cmd file or mutants.yaml: its content, or why it
// couldn't be read.
type pieceFile struct {
	shown string // its path as lines name it, the root's prefix in front
	data  []byte
	err   error
}

// machineFacts is what a root holds for one spec/<machine>/spine.yaml.
type machineFacts struct {
	name      string
	behaviors bool       // spec/<machine>/behaviors/ is a folder
	checks    bool       // checks/<machine>/ is a folder
	adapter   *pieceFile // conformance/adapter_<machine>.cmd, or nil when there is none
	margin    *pieceFile // conformance/margin_<machine>, or nil when there is none
	expected  *pieceFile // spec/<machine>/conform.expected, or nil when there is none
	layout    bool       // spec/<machine>/drawing.yaml exists
	drawing   *pieceFile // spec/<machine>/drawing.svg, or nil when there is none
}

// rootFacts is what a root holds, as far as its steps depend on it.
type rootFacts struct {
	prefix    string
	machines  []machineFacts
	checks    *pieceFile  // checks/run.cmd, or nil when there is none
	mutants   *pieceFile  // mutation/mutants.yaml, or nil when there is none
	mutations []pieceFile // every mutation/mutate_*.cmd, by name
}

// config is what every root's steps share.
type config struct {
	spine   string // the toolkit's spine, an absolute path
	reports string // the folder for JUnit reports, an absolute path, or empty for none
	full    bool
}

// junit is the arguments that make a spine step write its JUnit report, when reports are wanted.
func (c config) junit(name string) []string {
	if c.reports == "" {
		return nil
	}
	return []string{"--junit", c.reports + "/" + name + ".xml"}
}

// command is a program a step runs.
type command struct {
	argv   []string
	dir    string // the folder it runs from: a root's prefix, empty for the folder ./verify is in
	inRoot bool   // with the toolkit's folder first on PATH and VERIFY_SPINE set, as a root's commands run
	stdin  *string
	shown  string // the .cmd file the command came from, or empty for spine
	quiet  bool   // its standard error is left out of its output
}

// step is one line of the run, and the lines under it. Exactly one of skip, lines, cmd and
// mutate is set: a step that doesn't run, a step that fails without running, a program to run,
// or the mutants in mutants.yaml to make and judge. With cmd, want is the drawing the program
// must print, when it is spine draw; record is the machine's record its run must match, when it
// is conform and the machine has one; and detail follows the name on the step's own line, such
// as the margin conform runs at.
type step struct {
	name   string
	detail string
	skip   string
	lines  []string
	cmd    *command
	mutate *mutation
	want   *pieceFile
	record *conformRecord
}

// group is steps run in turn. When the first fails and unsound is set, the rest don't run and
// unsound is printed as a skip line instead.
type group struct {
	steps   []step
	unsound string
}

// errorLine is an error line as the tools print it, without the indent.
func errorLine(code, where, message string) string {
	return finding.Line("error", code, where, message)
}

// guardStep runs guard over the changed files, given as git diff --name-only printed them.
func guardStep(branch, changed string, c config) step {
	stdin := changed + "\n"
	argv := append([]string{c.spine, "guard", "policy.yaml", "--branch", branch}, c.junit("guard")...)
	return step{name: "guard (" + branch + ")", cmd: &command{argv: argv, stdin: &stdin}}
}

// planRoot is every step for one root.
func planRoot(r rootFacts, c config) []group {
	p := r.prefix
	jp := strings.ReplaceAll(p, "/", "-")
	spineStep := func(name, sub string, args ...string) step {
		argv := append(append([]string{c.spine, sub}, args...), c.junit(jp+name)...)
		return step{cmd: &command{argv: argv}}
	}
	var out []group
	for _, m := range r.machines {
		spec := p + "spec/" + m.name + "/spine.yaml"
		g := group{unsound: m.name + ": other steps need a sound spine"}
		sound := spineStep(m.name+"-check", "check", spec)
		sound.name = m.name + ": spine is sound"
		g.steps = append(g.steps, sound)

		behaviors := step{name: m.name + ": behaviors match spine", skip: "no " + p + "spec/" + m.name + "/behaviors/"}
		if m.behaviors {
			behaviors = spineStep(m.name+"-behaviors", "behaviors", spec, p+"spec/"+m.name+"/behaviors")
			behaviors.name = m.name + ": behaviors match spine"
		}
		stale := step{name: m.name + ": checks cite current spine", skip: "no " + p + "checks/" + m.name + "/"}
		if m.checks {
			stale = spineStep(m.name+"-stale", "stale", spec, p+"checks/"+m.name)
			stale.name = m.name + ": checks cite current spine"
		}

		conform := conformStep(m, p, c.spine, c.junit(jp+m.name+"-conform"))
		g.steps = append(g.steps, behaviors, stale, conform, drawingStep(m, p, c.spine))
		out = append(out, g)
	}
	if len(r.machines) == 0 {
		out = append(out, group{steps: []step{{name: "spines found", lines: []string{errorLine("no-machines", p+"spec", "no "+p+"spec/*/spine.yaml")}}}})
	}

	out = append(out, group{steps: []step{checksStep(r.checks, p)}})

	switch {
	case !c.full:
		out = append(out, group{steps: []step{{name: "mutants killed", skip: "fast mode; --full runs them"}}})
	case r.mutants == nil && len(r.mutations) == 0:
		out = append(out, group{steps: []step{{name: "mutants killed", lines: []string{errorLine("no-mutation", p+"mutation", "no "+p+"mutation/mutants.yaml or mutate_*.cmd")}}}})
	default:
		if r.mutants != nil {
			out = append(out, group{steps: []step{mutantsStep(r, c.spine)}})
		}
		for _, f := range r.mutations {
			name := strings.TrimSuffix(path.Base(f.shown), ".cmd")
			out = append(out, group{steps: []step{rootCommand("mutants killed ("+name+")", f, p)}})
		}
	}
	return out
}

// conformStep runs conform on a machine with its adapter's line, at its margin, from the root at
// prefix p. A machine with a record is held to it (#136).
func conformStep(m machineFacts, p, spine string, junit []string) step {
	s := step{name: m.name + ": code conforms to spine"}
	if m.expected != nil {
		s.name = m.name + ": code matches its record"
	}
	var line string
	if m.adapter == nil {
		s.lines = append(s.lines, errorLine("no-adapter", m.name, p+"conformance/adapter_"+m.name+".cmd not found"))
	} else if l, _, bad := commandLine(*m.adapter); bad != "" {
		s.lines = append(s.lines, bad)
	} else {
		line = l
	}
	k, bad := conformMargin(m.margin)
	if bad != "" {
		s.lines = append(s.lines, bad)
	}
	if m.expected != nil {
		r, problems := readRecord(*m.expected)
		s.lines = append(s.lines, problems...)
		s.record = r
	}
	if s.lines != nil {
		return step{name: s.name, lines: s.lines}
	}
	argv := append([]string{spine, "conform", "spec/" + m.name + "/spine.yaml", "--adapter-cmd", line, "--margin", k}, junit...)
	s.cmd = &command{argv: argv, dir: p, inRoot: true}
	s.detail = " at margin " + k
	if s.record != nil {
		s.detail += ", " + count(s.record.divergences, "divergence", "divergences") + " and " + count(s.record.untried, "untried case", "untried cases")
	}
	return s
}

// conformMargin reads a machine's margin file, conformance/margin_<machine>: one whole number of
// 0 or more, in the digits 0 to 9, on one line, with one line ending after it at most. Without
// the file the margin is 1, conform's own. bad is the bad-margin error line when the file holds
// no such number.
func conformMargin(f *pieceFile) (k, bad string) {
	if f == nil {
		return "1", ""
	}
	if f.err != nil {
		return "", errorLine("bad-margin", f.shown, "cannot be read: "+f.err.Error())
	}
	text := string(f.data)
	line, found := strings.CutSuffix(text, "\r\n")
	if !found {
		line = strings.TrimSuffix(text, "\n")
	}
	n, err := strconv.Atoi(line)
	if line == "" || strings.Trim(line, "0123456789") != "" || err != nil {
		return "", errorLine("bad-margin", f.shown, "holds no whole number of 0 or more on one line")
	}
	return strconv.Itoa(n), ""
}

// conformRecord is a machine's spec/<machine>/conform.expected, read (#136): the error lines of
// a conform run that the code must give, kept while the spine is ahead of the code.
type conformRecord struct {
	shown       string
	lines       []recordLine // its diverges and untried-case lines, in its order
	divergences int          // its different diverges lines
	untried     int          // its different untried-case lines
}

// recordLine is a line of a record, with its runs of spaces made one, and its line number.
type recordLine struct {
	text string
	n    int
}

// readRecord reads a record: lines that are diverges or untried-case error lines, comments, which
// start with #, or blank. The line after a diverges line classifies it, as # change, <where it is
// decided> or # defect, <tracker item>. problems are its bad-record lines; with any, there is no
// record and conform doesn't run.
func readRecord(f pieceFile) (r *conformRecord, problems []string) {
	if f.err != nil {
		return nil, []string{errorLine("bad-record", f.shown, "cannot be read: "+f.err.Error())}
	}
	if !utf8.Valid(f.data) {
		return nil, []string{errorLine("bad-record", f.shown, "cannot be read: not UTF-8")}
	}
	r = &conformRecord{shown: f.shown}
	lines := strings.Split(strings.TrimSuffix(strings.ReplaceAll(string(f.data), "\r\n", "\n"), "\n"), "\n")
	held := map[string]bool{}
	for i, l := range lines {
		at := f.shown + ":" + strconv.Itoa(i+1)
		w := strings.Fields(l)
		switch {
		case len(w) == 0 || strings.HasPrefix(w[0], "#"):
			continue
		case len(w) < 3 || w[0] != "error" || w[1] != "diverges" && w[1] != "untried-case":
			problems = append(problems, errorLine("bad-record", at, "is none of a diverges or untried-case error line, a comment or a blank"))
			continue
		case w[1] == "diverges" && !classifies(lines, i+1):
			problems = append(problems, errorLine("bad-record", at, "the line after a diverges line classifies it: # change, <where it is decided> or # defect, <tracker item>"))
		}
		text := strings.Join(w, " ")
		r.lines = append(r.lines, recordLine{text: text, n: i + 1})
		switch {
		case held[text]:
		case w[1] == "diverges":
			r.divergences++
		default:
			r.untried++
		}
		held[text] = true
	}
	if problems != nil {
		return nil, problems
	}
	return r, nil
}

// classifies is whether lines[i] is there and classifies a divergence.
func classifies(lines []string, i int) bool {
	if i >= len(lines) {
		return false
	}
	l := strings.TrimSpace(lines[i])
	for _, kind := range []string{"# change, ", "# defect, "} {
		if rest, ok := strings.CutPrefix(l, kind); ok && strings.TrimSpace(rest) != "" {
			return true
		}
	}
	return false
}

// matched is a conform step's outcome when its machine has a record: conform's own when it
// couldn't start, exited other than 0 or 1, or stopped at adapter-failed, which a record can't
// hold, as there is nothing to compare; otherwise whether the run's error lines are the record's,
// as sets, with runs of spaces made one, with a not-recorded line for each line only in the run
// and a not-reproduced line for each line only in the record.
func matched(s step, o outcome) outcome {
	if o.startErr != "" || o.code != 0 && o.code != 1 {
		return o
	}
	var ran []string
	printed := map[string]bool{}
	for _, l := range strings.Split(o.out, "\n") {
		w := strings.Fields(l)
		if len(w) < 2 || w[0] != "error" {
			continue
		}
		if w[1] == "adapter-failed" {
			return o
		}
		line := strings.Join(w, " ")
		ran = append(ran, line)
		printed[line] = true
	}
	r := s.record
	held := map[string]bool{}
	for _, l := range r.lines {
		held[l.text] = true
	}
	var differ []string
	for _, l := range ran {
		if !held[l] {
			differ = append(differ, errorLine("not-recorded", r.shown, "the run printed "+l))
		}
	}
	for _, l := range r.lines {
		if !printed[l.text] {
			differ = append(differ, errorLine("not-reproduced", r.shown+":"+strconv.Itoa(l.n), "the run didn't print "+l.text))
		}
	}
	if differ != nil {
		return outcome{code: o.code, out: strings.Join(differ, "\n") + "\n"}
	}
	return outcome{ok: true, code: o.code, out: o.out}
}

// count is n and the word for that many.
func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

// judged is a step's outcome from its program's: the drawing it printed compared with the one the
// step wants, the run of conform compared with the machine's record, or the program's own.
func judged(s step, o outcome) outcome {
	switch {
	case s.want != nil:
		return compared(s, o)
	case s.record != nil:
		return matched(s, o)
	}
	return o
}

// drawingStep checks that a machine's drawing.svg is what spine draw makes of its spine and
// layout (#108): spine draw's errors when it can't draw, stale-drawing when what it prints is
// different, as compared judges.
func drawingStep(m machineFacts, p, spine string) step {
	name := m.name + ": drawing matches spine"
	dir := p + "spec/" + m.name + "/"
	switch {
	case !m.layout:
		return step{name: name, skip: "no " + dir + "drawing.yaml"}
	case m.drawing == nil:
		return step{name: name, lines: []string{errorLine("no-drawing", dir+"drawing.svg", "not found; "+redraw(dir))}}
	case m.drawing.err != nil:
		return step{name: name, lines: []string{errorLine("no-drawing", dir+"drawing.svg", "cannot be read: "+m.drawing.err.Error())}}
	}
	argv := []string{spine, "draw", dir + "spine.yaml", dir + "drawing.yaml"}
	return step{name: name, cmd: &command{argv: argv, quiet: true}, want: m.drawing}
}

// redraw says how to write a machine's drawing again.
func redraw(dir string) string {
	return "write it with spine draw spine.yaml drawing.yaml > drawing.svg, run in " + strings.TrimSuffix(dir, "/")
}

// compared is a drawing step's outcome: spine draw's when it fails, otherwise whether what it
// printed is the drawing the step wants.
func compared(s step, o outcome) outcome {
	switch {
	case o.startErr != "" || !o.ok:
		return o
	case o.out == string(s.want.data):
		return outcome{ok: true, out: s.want.shown + " is what spine draw makes\n"}
	}
	dir := strings.TrimSuffix(s.want.shown, "drawing.svg")
	return outcome{out: errorLine("stale-drawing", s.want.shown, "differs from what spine draw makes of spine.yaml and drawing.yaml; "+redraw(dir)) + "\n"}
}

// checksStep runs the content checks, from the root at prefix p, and skips them when the root has
// none (#148): the spine's verdict doesn't use them, and the skip line says what goes unchecked.
func checksStep(f *pieceFile, p string) step {
	if f == nil {
		return step{name: "content checks", skip: "no " + p + "checks/run.cmd: data, counts and timing are unchecked"}
	}
	return rootCommand("content checks", *f, p)
}

// mutantsStep makes and judges the mutants in mutants.yaml. Each copy runs the steps that read
// src/, the machines' conform and the content checks, without JUnit reports.
func mutantsStep(r rootFacts, spine string) step {
	s := step{name: "mutants killed (mutants.yaml)"}
	mutants, problems := readMutants(*r.mutants)
	if problems != nil {
		s.lines = problems
		return s
	}
	var oracle []step
	for _, m := range r.machines {
		oracle = append(oracle, conformStep(m, r.prefix, spine, nil))
	}
	oracle = append(oracle, checksStep(r.checks, r.prefix))
	s.mutate = &mutation{prefix: r.prefix, shown: r.mutants.shown, mutants: mutants, oracle: oracle}
	return s
}

// rootCommand is a step that runs a .cmd file's command from the root.
func rootCommand(name string, f pieceFile, p string) step {
	_, words, bad := commandLine(f)
	if bad != "" {
		return step{name: name, lines: []string{bad}}
	}
	return step{name: name, cmd: &command{argv: words, dir: p, inRoot: true, shown: f.shown}}
}

// commandLine reads a .cmd file as spine conform reads --adapter-cmd: one line, with one line
// ending after it at most, split by shell quoting rules. bad is the bad-command error line when
// the file holds no single command line.
func commandLine(f pieceFile) (line string, words []string, bad string) {
	badCommand := func(why string) (string, []string, string) {
		return "", nil, errorLine("bad-command", f.shown, why)
	}
	if f.err != nil {
		return badCommand("cannot be read: " + f.err.Error())
	}
	if !utf8.Valid(f.data) {
		return badCommand("cannot be read: not UTF-8")
	}
	text := string(f.data)
	line, found := strings.CutSuffix(text, "\r\n")
	if !found {
		line = strings.TrimSuffix(text, "\n")
	}
	if strings.ContainsAny(line, "\r\n") {
		return badCommand("holds more than one line")
	}
	words, err := shlex.Split(line)
	if err != nil {
		return badCommand("cannot be split: " + err.Error())
	}
	if len(words) == 0 {
		return badCommand("the command is empty")
	}
	return line, words, ""
}

// outcome is how a step's program ended, and whether the step passed.
type outcome struct {
	startErr string // why it couldn't be started, or empty
	ok       bool   // the step passed: the program exited 0, unless the step judges its run
	code     int    // the program's exit code, when it ran
	out      string // its standard output and standard error, as written, or the step's lines
}

// verdict is what a step prints: its line, then the lines under it, indented. A failing step
// shows its output without info lines; a passing one shows its output only when verbose.
func verdict(s step, o outcome, verbose bool) []string {
	switch {
	case s.skip != "":
		return []string{"skip  " + s.name + " (" + s.skip + ")"}
	case s.lines != nil:
		return failed(s.name, s.lines)
	case o.startErr != "":
		return failed(s.name+s.detail, []string{startFailure(s.cmd, o.startErr)})
	}
	head := "ok    " + s.name + s.detail
	if !o.ok {
		head = "FAIL  " + s.name + s.detail
	} else if !verbose {
		return []string{head}
	}
	out := []string{head}
	for _, l := range strings.Split(strings.TrimRight(o.out, "\n"), "\n") {
		if !o.ok && strings.HasPrefix(l, "info ") {
			continue
		}
		out = append(out, "      "+l)
	}
	return out
}

// startFailure is the line for a command that couldn't be started: bad-command for a root's
// command, the system's reason for spine.
func startFailure(c *command, why string) string {
	if c.shown == "" {
		return why
	}
	return errorLine("bad-command", c.shown, "cannot run "+c.argv[0]+": "+why)
}

func failed(name string, lines []string) []string {
	out := []string{"FAIL  " + name}
	for _, l := range lines {
		out = append(out, "      "+l)
	}
	return out
}

// passed is whether a step counts as passing in the summary; a skip does.
func passed(s step, o outcome) bool {
	return s.skip != "" || (s.lines == nil && o.startErr == "" && o.ok)
}

// records is what the records of the machines that matched theirs hold, over every root.
type records struct {
	machines, divergences, untried int
}

// summary is the last line, and the exit code, from the steps that failed and what the records
// that matched hold.
func summary(failures []string, r records) (string, int) {
	switch {
	case len(failures) == 0 && r.machines > 0:
		return "-- all steps passed, with " + count(r.divergences, "divergence", "divergences") + " and " + count(r.untried, "untried case", "untried cases") + " recorded", 0
	case len(failures) == 0:
		return "-- all steps passed", 0
	}
	return fmt.Sprintf("-- %d step(s) failed: %s", len(failures), strings.Join(failures, ", ")), 1
}

// label is what goes in front of a root's failed steps in the summary.
func label(prefix string) string {
	if prefix == "" {
		return ""
	}
	return strings.TrimSuffix(prefix, "/") + ": "
}
