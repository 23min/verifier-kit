package verify

// The decisions in plan.go, each tested without reading a file or starting a program (ADR 0007,
// decision 1). The record test runs them all again through ./verify.

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestParseArgs(t *testing.T) {
	for _, c := range []struct {
		args []string
		want options
		err  string
	}{
		{nil, options{}, ""},
		{[]string{"--full", "examples/notes"}, options{full: true, root: "examples/notes"}, ""},
		{[]string{"--full", "--help", "--bogus"}, options{help: true}, ""},
		{[]string{"-h"}, options{help: true}, ""},
		{[]string{"--bogus", "--help"}, options{}, "unknown argument --bogus"},
		{[]string{"-"}, options{}, "unknown argument -"},
		{[]string{"a", "b"}, options{root: "a"}, "only one ROOT, got a and b"},
	} {
		got, err := parseArgs(c.args)
		if msg := errText(err); msg != c.err || (err == nil && got != c.want) {
			t.Errorf("parseArgs(%q) = %+v, %q; want %+v, %q", c.args, got, msg, c.want, c.err)
		}
	}
}

func TestPrefixAndRoots(t *testing.T) {
	for abs, want := range map[string]string{"/kit": "", "/kit/examples/notes": "examples/notes/", "/kitten": "/kitten/", "/elsewhere": "/elsewhere/"} {
		if got := prefix(abs, "/kit"); got != want {
			t.Errorf("prefix(%q) = %q, want %q", abs, got, want)
		}
	}
	for _, c := range []struct {
		hasSpec  bool
		examples []string
		want     []string
	}{
		{true, []string{"a"}, []string{""}},
		{false, nil, []string{""}},
		{false, []string{"a", "b"}, []string{"examples/a/", "examples/b/"}},
	} {
		if got := roots(c.hasSpec, c.examples); !reflect.DeepEqual(got, c.want) {
			t.Errorf("roots(%v, %q) = %q, want %q", c.hasSpec, c.examples, got, c.want)
		}
	}
}

func TestCommandLine(t *testing.T) {
	bad := func(why string) string { return errorLine("bad-command", "r/x.cmd", why) }
	for _, c := range []struct {
		data  string
		err   error
		line  string
		words []string
		bad   string
	}{
		{data: "env A=1 prog 'two words'\n", line: "env A=1 prog 'two words'", words: []string{"env", "A=1", "prog", "two words"}},
		{data: "prog\r\n", line: "prog", words: []string{"prog"}},
		{data: "prog", line: "prog", words: []string{"prog"}},
		{data: "prog\n\n", bad: bad("holds more than one line")},
		{data: "prog\r", bad: bad("holds more than one line")},
		{data: "   \n", bad: bad("the command is empty")},
		{data: "", bad: bad("the command is empty")},
		{data: `prog "a\$b" "a\b" 'a\$b' a\$b` + "\n", line: `prog "a\$b" "a\b" 'a\$b' a\$b`, words: []string{"prog", "a$b", `a\b`, `a\$b`, "a$b"}},
		{data: "prog \"open\n", bad: bad("cannot be split: no closing quotation")},
		{data: "prog \\", bad: bad("cannot be split: no escaped character")},
		{data: "\xff\n", bad: bad("cannot be read: not UTF-8")},
		{err: errors.New("Permission denied"), bad: bad("cannot be read: Permission denied")},
	} {
		line, words, b := commandLine(pieceFile{shown: "r/x.cmd", data: []byte(c.data), err: c.err})
		if line != c.line || !reflect.DeepEqual(words, c.words) || b != c.bad {
			t.Errorf("commandLine(%q) = %q, %q, %q; want %q, %q, %q", c.data, line, words, b, c.line, c.words, c.bad)
		}
	}
}

func TestConformMargin(t *testing.T) {
	bad := errorLine("bad-margin", "r/conformance/margin_x", "holds no whole number of 0 or more on one line")
	for _, c := range []struct {
		data string
		err  error
		k    string
		bad  string
	}{
		{data: "2\n", k: "2"},
		{data: "0", k: "0"},
		{data: "007\r\n", k: "7"},
		{data: "", bad: bad},
		{data: "\n", bad: bad},
		{data: " 2\n", bad: bad},
		{data: "+2\n", bad: bad},
		{data: "-1\n", bad: bad},
		{data: "2\n\n", bad: bad},
		{data: "1\n2\n", bad: bad},
		{data: "two\n", bad: bad},
		{data: "99999999999999999999\n", bad: bad},
		{err: errors.New("Is a directory"), bad: errorLine("bad-margin", "r/conformance/margin_x", "cannot be read: Is a directory")},
	} {
		k, b := conformMargin(&pieceFile{shown: "r/conformance/margin_x", data: []byte(c.data), err: c.err})
		if k != c.k || b != c.bad {
			t.Errorf("conformMargin(%q) = %q, %q; want %q, %q", c.data, k, b, c.k, c.bad)
		}
	}
	if k, b := conformMargin(nil); k != "1" || b != "" {
		t.Errorf("conformMargin(nil) = %q, %q; want 1", k, b)
	}
}

// fanRecord is a record of two divergences, the second given twice, and a case they block.
const fanRecord = `# The fan's run at margin 1, before the build.
error   diverges           off/spin: after spin(): spine expects ok in on, code gave rejected in off
# change, chapter.md §2

error diverges on/stop: after spin() -> stop(): spine expects ok in off, code gave ok in on
# defect, #12
error   untried-case       on/spin: not tried: the code diverged on the way to on, at off/spin
error   diverges           on/stop: after spin() -> stop(): spine expects ok in off, code gave ok in on
# defect, #12
`

func TestReadRecord(t *testing.T) {
	r, problems := readRecord(pieceFile{shown: "spec/fan/conform.expected", data: []byte(fanRecord)})
	want := &conformRecord{shown: "spec/fan/conform.expected", divergences: 2, untried: 1, lines: []recordLine{
		{"error diverges off/spin: after spin(): spine expects ok in on, code gave rejected in off", 2},
		{"error diverges on/stop: after spin() -> stop(): spine expects ok in off, code gave ok in on", 5},
		{"error untried-case on/spin: not tried: the code diverged on the way to on, at off/spin", 7},
		{"error diverges on/stop: after spin() -> stop(): spine expects ok in off, code gave ok in on", 8},
	}}
	if problems != nil || !reflect.DeepEqual(r, want) {
		t.Errorf("readRecord(fanRecord) = %+v, %q; want %+v", r, problems, want)
	}
	if r, problems := readRecord(pieceFile{shown: "e", data: []byte("\r\n# nothing recorded\r\n")}); problems != nil || len(r.lines) != 0 {
		t.Errorf("readRecord of comments alone = %+v, %q", r, problems)
	}

	bad := func(at, why string) string { return errorLine("bad-record", at, why) }
	unclassified := "the line after a diverges line classifies it: # change, <where it is decided> or # defect, <tracker item>"
	none := "is none of a diverges or untried-case error line, a comment or a blank"
	for _, c := range []struct {
		data string
		err  error
		want []string
	}{
		{err: errors.New("Is a directory"), want: []string{bad("e", "cannot be read: Is a directory")}},
		{data: "\xff\n", want: []string{bad("e", "cannot be read: not UTF-8")}},
		{data: "error diverges a/b: x\n", want: []string{bad("e:1", unclassified)}},
		{data: "error diverges a/b: x\n\n# change, here\n", want: []string{bad("e:1", unclassified)}},
		{data: "error diverges a/b: x\n#change, here\n", want: []string{bad("e:1", unclassified)}},
		{data: "error diverges a/b: x\n# change,\n", want: []string{bad("e:1", unclassified)}},
		{data: "error diverges a/b: x\n# fixed, later\n", want: []string{bad("e:1", unclassified)}},
		{data: "error diverges a/b: x\n# defect, #3\n", want: nil},
		{data: "error   adapter-failed     notes: the adapter exited\n", want: []string{bad("e:1", none)}},
		{data: "info    coverage           25 sequences\n-- 1 errors, 2 findings\n", want: []string{bad("e:1", none), bad("e:2", none)}},
		{data: "error diverges\nerror untried-case a/b: x\n", want: []string{bad("e:1", none)}},
	} {
		_, problems := readRecord(pieceFile{shown: "e", data: []byte(c.data), err: c.err})
		if !reflect.DeepEqual(problems, c.want) {
			t.Errorf("readRecord(%q) gave %q, want %q", c.data, problems, c.want)
		}
	}
}

func TestMatched(t *testing.T) {
	r, _ := readRecord(pieceFile{shown: "spec/fan/conform.expected", data: []byte(fanRecord)})
	s := step{name: "fan: code matches its record", cmd: &command{argv: []string{"/s", "conform"}}, record: r}
	same := `error   diverges           off/spin: after spin(): spine expects ok in on, code gave rejected in off
error   untried-case       on/spin: not tried: the code diverged on the way to on, at off/spin
error   diverges           on/stop: after spin() -> stop(): spine expects ok in off, code gave ok in on
info    coverage           9 sequences, margin 1: 4 of 6 state/event/variable cases exercised
-- 3 errors, 4 findings
`
	notRecorded := errorLine("not-recorded", "spec/fan/conform.expected", "the run printed error diverges on/spin: after spin() -> spin(): spine expects ok in on, code gave ok in off")
	notReproduced := func(n int, line string) string {
		return errorLine("not-reproduced", "spec/fan/conform.expected:"+strconv.Itoa(n), "the run didn't print "+line)
	}
	stop := "error diverges on/stop: after spin() -> stop(): spine expects ok in off, code gave ok in on"
	for _, c := range []struct {
		o, want outcome
	}{
		{outcome{code: 1, out: same}, outcome{ok: true, code: 1, out: same}},
		{outcome{code: 1, out: strings.Replace(same, "error   untried-case       on/spin: not tried: the code diverged on the way to on, at off/spin\n", "", 1) +
			"error   diverges           on/spin: after spin() -> spin(): spine expects ok in on, code gave ok in off\n"},
			outcome{code: 1, out: notRecorded + "\n" + notReproduced(7, "error untried-case on/spin: not tried: the code diverged on the way to on, at off/spin") + "\n"}},
		{outcome{ok: true, out: "info    coverage           9 sequences\n-- 0 errors, 1 findings\n"},
			outcome{out: notReproduced(2, "error diverges off/spin: after spin(): spine expects ok in on, code gave rejected in off") + "\n" +
				notReproduced(5, stop) + "\n" + notReproduced(7, "error untried-case on/spin: not tried: the code diverged on the way to on, at off/spin") + "\n" + notReproduced(8, stop) + "\n"}},
		{outcome{code: 1, out: "error   adapter-failed     notes: the adapter exited\n-- 1 errors, 1 findings\n"},
			outcome{code: 1, out: "error   adapter-failed     notes: the adapter exited\n-- 1 errors, 1 findings\n"}},
		{outcome{code: 2, out: "panic: x\n"}, outcome{code: 2, out: "panic: x\n"}},
		{outcome{code: -1}, outcome{code: -1}},
		{outcome{startErr: "Permission denied"}, outcome{startErr: "Permission denied"}},
	} {
		if got := matched(s, c.o); got != c.want {
			t.Errorf("matched(%+v) =\n%+v, want\n%+v", c.o, got, c.want)
		}
		if got := judged(s, c.o); got != c.want {
			t.Errorf("judged(%+v) = %+v, want %+v", c.o, got, c.want)
		}
	}
	if o := (outcome{code: 1, out: "error x\n"}); judged(step{cmd: s.cmd}, o) != o {
		t.Errorf("judged changed the outcome of a step that doesn't judge its run")
	}
}

func TestPlanRoot(t *testing.T) {
	c := config{spine: "/kit/tools/bin/spine", reports: "/reports", full: true}
	r := rootFacts{
		prefix: "examples/x/",
		machines: []machineFacts{
			{name: "lamp", behaviors: true, adapter: &pieceFile{shown: "examples/x/conformance/adapter_lamp.cmd", data: []byte("adapt 'a b'\n")},
				margin: &pieceFile{shown: "examples/x/conformance/margin_lamp", data: []byte("2\n")},
				layout: true, drawing: &pieceFile{shown: "examples/x/spec/lamp/drawing.svg", data: []byte("<svg/>\n")}},
			{name: "door", checks: true, layout: true, margin: &pieceFile{shown: "examples/x/conformance/margin_door", data: []byte("two\n")}},
			{name: "fan", adapter: &pieceFile{shown: "examples/x/conformance/adapter_fan.cmd", data: []byte("adapt\n")},
				expected: &pieceFile{shown: "examples/x/spec/fan/conform.expected", data: []byte(fanRecord)}},
			{name: "bell", adapter: &pieceFile{shown: "examples/x/conformance/adapter_bell.cmd", data: []byte("adapt\n")},
				expected: &pieceFile{shown: "examples/x/spec/bell/conform.expected", data: []byte("error   diverges           a/b: x\n")}},
		},
		mutations: []pieceFile{{shown: "examples/x/mutation/mutate_one.cmd", data: []byte("mutate\n")}},
	}
	want := []string{
		"unless sound: lamp: other steps need a sound spine",
		"lamp: spine is sound: /kit/tools/bin/spine check examples/x/spec/lamp/spine.yaml --junit /reports/examples-x-lamp-check.xml",
		"lamp: behaviors match spine: /kit/tools/bin/spine behaviors examples/x/spec/lamp/spine.yaml examples/x/spec/lamp/behaviors --junit /reports/examples-x-lamp-behaviors.xml",
		"lamp: checks cite current spine: skip no examples/x/checks/lamp/",
		"lamp: code conforms to spine at margin 2: in examples/x/: /kit/tools/bin/spine conform spec/lamp/spine.yaml --adapter-cmd adapt 'a b' --margin 2 --junit /reports/examples-x-lamp-conform.xml",
		"lamp: drawing matches spine: /kit/tools/bin/spine draw examples/x/spec/lamp/spine.yaml examples/x/spec/lamp/drawing.yaml, printing examples/x/spec/lamp/drawing.svg",
		"unless sound: door: other steps need a sound spine",
		"door: spine is sound: /kit/tools/bin/spine check examples/x/spec/door/spine.yaml --junit /reports/examples-x-door-check.xml",
		"door: behaviors match spine: skip no examples/x/spec/door/behaviors/",
		"door: checks cite current spine: /kit/tools/bin/spine stale examples/x/spec/door/spine.yaml examples/x/checks/door --junit /reports/examples-x-door-stale.xml",
		"door: code conforms to spine: fails error   no-adapter         door: examples/x/conformance/adapter_door.cmd not found | error   bad-margin         examples/x/conformance/margin_door: holds no whole number of 0 or more on one line",
		"door: drawing matches spine: fails error   no-drawing         examples/x/spec/door/drawing.svg: not found; write it with spine draw spine.yaml drawing.yaml > drawing.svg, run in examples/x/spec/door",
		"unless sound: fan: other steps need a sound spine",
		"fan: spine is sound: /kit/tools/bin/spine check examples/x/spec/fan/spine.yaml --junit /reports/examples-x-fan-check.xml",
		"fan: behaviors match spine: skip no examples/x/spec/fan/behaviors/",
		"fan: checks cite current spine: skip no examples/x/checks/fan/",
		"fan: code matches its record at margin 1, 2 divergences and 1 untried case: in examples/x/: /kit/tools/bin/spine conform spec/fan/spine.yaml --adapter-cmd adapt --margin 1 --junit /reports/examples-x-fan-conform.xml",
		"fan: drawing matches spine: skip no examples/x/spec/fan/drawing.yaml",
		"unless sound: bell: other steps need a sound spine",
		"bell: spine is sound: /kit/tools/bin/spine check examples/x/spec/bell/spine.yaml --junit /reports/examples-x-bell-check.xml",
		"bell: behaviors match spine: skip no examples/x/spec/bell/behaviors/",
		"bell: checks cite current spine: skip no examples/x/checks/bell/",
		"bell: code matches its record: fails error   bad-record         examples/x/spec/bell/conform.expected:1: the line after a diverges line classifies it: # change, <where it is decided> or # defect, <tracker item>",
		"bell: drawing matches spine: skip no examples/x/spec/bell/drawing.yaml",
		"content checks: fails error   no-checks          examples/x/checks: no examples/x/checks/run.cmd",
		"mutants killed (mutate_one): in examples/x/: mutate",
	}
	if got := describe(planRoot(r, c)); !reflect.DeepEqual(got, want) {
		t.Errorf("planRoot gave\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	none := rootFacts{checks: &pieceFile{shown: "checks/run.cmd", data: []byte("run\n")}}
	want = []string{
		"spines found: fails error   no-machines        spec: no spec/*/spine.yaml",
		"content checks: in : run",
		"mutants killed: fails error   no-mutation        mutation: no mutation/mutants.yaml or mutate_*.cmd",
	}
	if got := describe(planRoot(none, config{spine: "/s", full: true})); !reflect.DeepEqual(got, want) {
		t.Errorf("planRoot without machines gave\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if got := describe(planRoot(none, config{spine: "/s"}))[2]; got != "mutants killed: skip fast mode; --full runs them" {
		t.Errorf("planRoot in fast mode gave %q", got)
	}

	g := guardStep("main", "src/a.py", config{spine: "/s"})
	if got := strings.Join(g.cmd.argv, " "); g.name != "guard (main)" || got != "/s guard policy.yaml --branch main" || *g.cmd.stdin != "src/a.py\n" {
		t.Errorf("guardStep gave %q: %s with %q", g.name, got, *g.cmd.stdin)
	}
}

// describe is a line per step of the groups, and one before a group that stops when its first
// step fails.
func describe(groups []group) []string {
	var out []string
	for _, g := range groups {
		if g.unsound != "" {
			out = append(out, "unless sound: "+g.unsound)
		}
		for _, s := range g.steps {
			switch {
			case s.skip != "":
				out = append(out, s.name+": skip "+s.skip)
			case s.lines != nil:
				out = append(out, s.name+": fails "+strings.Join(s.lines, " | "))
			case s.mutate != nil:
				out = append(out, s.name+": "+fmt.Sprint(len(s.mutate.mutants))+" mutants of "+s.mutate.shown+", each through "+strings.Join(describe([]group{{steps: s.mutate.oracle}}), " | "))
			case s.want != nil:
				out = append(out, s.name+": "+strings.Join(s.cmd.argv, " ")+", printing "+s.want.shown)
			case s.cmd.inRoot:
				out = append(out, s.name+s.detail+": in "+s.cmd.dir+": "+strings.Join(s.cmd.argv, " "))
			default:
				out = append(out, s.name+": "+strings.Join(s.cmd.argv, " "))
			}
		}
	}
	return out
}

func TestVerdict(t *testing.T) {
	run := step{name: "content checks", cmd: &command{argv: []string{"prog"}, shown: "checks/run.cmd"}}
	spine := step{name: "lamp: spine is sound", cmd: &command{argv: []string{"/s"}}}
	conform := step{name: "lamp: code conforms to spine", detail: " at margin 2", cmd: &command{argv: []string{"/s"}}}
	recorded := step{name: "fan: code matches its record", detail: " at margin 1, 2 divergences and 1 untried case", cmd: &command{argv: []string{"/s"}}}
	output := "info    one\nerror   two\n-- 1 errors\n\n"
	for _, c := range []struct {
		s       step
		o       outcome
		verbose bool
		want    []string
	}{
		{run, outcome{ok: true, out: output}, false, []string{"ok    content checks"}},
		{run, outcome{ok: true, out: output}, true, []string{"ok    content checks", "      info    one", "      error   two", "      -- 1 errors"}},
		{run, outcome{out: output}, false, []string{"FAIL  content checks", "      error   two", "      -- 1 errors"}},
		{run, outcome{}, false, []string{"FAIL  content checks", "      "}},
		{run, outcome{startErr: "No such file or directory"}, false, []string{"FAIL  content checks", "      error   bad-command        checks/run.cmd: cannot run prog: No such file or directory"}},
		{spine, outcome{startErr: "Permission denied"}, false, []string{"FAIL  lamp: spine is sound", "      Permission denied"}},
		{conform, outcome{ok: true, out: output}, false, []string{"ok    lamp: code conforms to spine at margin 2"}},
		{conform, outcome{out: output}, false, []string{"FAIL  lamp: code conforms to spine at margin 2", "      error   two", "      -- 1 errors"}},
		{conform, outcome{startErr: "Permission denied"}, false, []string{"FAIL  lamp: code conforms to spine at margin 2", "      Permission denied"}},
		{recorded, outcome{ok: true, out: output}, false, []string{"ok    fan: code matches its record at margin 1, 2 divergences and 1 untried case"}},
		{recorded, outcome{out: "error   not-recorded       x\n"}, false, []string{"FAIL  fan: code matches its record at margin 1, 2 divergences and 1 untried case", "      error   not-recorded       x"}},
		{step{name: "guard", skip: "VERIFY_BASE not set"}, outcome{}, true, []string{"skip  guard (VERIFY_BASE not set)"}},
		{step{name: "spines found", lines: []string{"error a", "error b"}}, outcome{}, false, []string{"FAIL  spines found", "      error a", "      error b"}},
	} {
		if got := verdict(c.s, c.o, c.verbose); !reflect.DeepEqual(got, c.want) {
			t.Errorf("verdict(%s, %+v, %v) = %q, want %q", c.s.name, c.o, c.verbose, got, c.want)
		}
	}
	for _, c := range []struct {
		s    step
		o    outcome
		want bool
	}{
		{run, outcome{ok: true}, true},
		{run, outcome{}, false},
		{run, outcome{ok: true, startErr: "x"}, false},
		{step{skip: "why"}, outcome{}, true},
		{step{lines: []string{"error"}}, outcome{ok: true}, false},
	} {
		if got := passed(c.s, c.o); got != c.want {
			t.Errorf("passed(%+v, %+v) = %v, want %v", c.s, c.o, got, c.want)
		}
	}
}

func TestCompared(t *testing.T) {
	s := step{name: "lamp: drawing matches spine", cmd: &command{argv: []string{"/s", "draw"}, quiet: true},
		want: &pieceFile{shown: "spec/lamp/drawing.svg", data: []byte("<svg/>\n")}}
	for _, c := range []struct {
		o, want outcome
	}{
		{outcome{ok: true, out: "<svg/>\n"}, outcome{ok: true, out: "spec/lamp/drawing.svg is what spine draw makes\n"}},
		{outcome{ok: true, out: "<svg></svg>\n"}, outcome{out: errorLine("stale-drawing", "spec/lamp/drawing.svg",
			"differs from what spine draw makes of spine.yaml and drawing.yaml; write it with spine draw spine.yaml drawing.yaml > drawing.svg, run in spec/lamp") + "\n"}},
		{outcome{out: "error   missing-key ...\n"}, outcome{out: "error   missing-key ...\n"}},
		{outcome{startErr: "Permission denied"}, outcome{startErr: "Permission denied"}},
	} {
		if got := compared(s, c.o); got != c.want {
			t.Errorf("compared(%+v) = %+v, want %+v", c.o, got, c.want)
		}
	}
}

func TestSummary(t *testing.T) {
	for _, c := range []struct {
		failures []string
		r        records
		line     string
		code     int
	}{
		{nil, records{}, "-- all steps passed", 0},
		{nil, records{machines: 2, divergences: 17, untried: 14}, "-- all steps passed, with 17 divergences and 14 untried cases recorded", 0},
		{nil, records{machines: 1, divergences: 1, untried: 1}, "-- all steps passed, with 1 divergence and 1 untried case recorded", 0},
		{nil, records{machines: 1}, "-- all steps passed, with 0 divergences and 0 untried cases recorded", 0},
		{[]string{"a: x", "y"}, records{}, "-- 2 step(s) failed: a: x, y", 1},
		{[]string{"a: x"}, records{machines: 1, divergences: 3}, "-- 1 step(s) failed: a: x", 1},
	} {
		if line, code := summary(c.failures, c.r); line != c.line || code != c.code {
			t.Errorf("summary(%q, %+v) = %q, %d; want %q, %d", c.failures, c.r, line, code, c.line, c.code)
		}
	}
	if label("examples/x/") != "examples/x: " || label("") != "" {
		t.Errorf("label gave %q and %q", label("examples/x/"), label(""))
	}
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func TestPlanMutants(t *testing.T) {
	adapter := &pieceFile{shown: "x/conformance/adapter_lamp.cmd", data: []byte("adapt\n")}
	r := rootFacts{
		prefix:    "x/",
		machines:  []machineFacts{{name: "lamp", adapter: adapter}, {name: "door"}},
		checks:    &pieceFile{shown: "x/checks/run.cmd", data: []byte("run\n")},
		mutants:   &pieceFile{shown: "x/mutation/mutants.yaml", data: []byte("- {name: m, file: src/a.py, find: a, replace: b}\n")},
		mutations: []pieceFile{{shown: "x/mutation/mutate_tool.cmd", data: []byte("tool\n")}},
	}
	got := describe(planRoot(r, config{spine: "/s", reports: "/reports", full: true}))
	want := []string{
		"mutants killed (mutants.yaml): 1 mutants of x/mutation/mutants.yaml, each through " +
			"lamp: code conforms to spine at margin 1: in x/: /s conform spec/lamp/spine.yaml --adapter-cmd adapt --margin 1 | " +
			"door: code conforms to spine: fails error   no-adapter         door: x/conformance/adapter_door.cmd not found | " +
			"content checks: in x/: run",
		"mutants killed (mutate_tool): in x/: tool",
	}
	if tail := got[len(got)-2:]; !reflect.DeepEqual(tail, want) {
		t.Errorf("planRoot with both forms gave\n%s\nwant\n%s", strings.Join(tail, "\n"), strings.Join(want, "\n"))
	}
	r.mutants.data = []byte("[]\n")
	if got := describe(planRoot(r, config{spine: "/s", full: true})); got[len(got)-2] != "mutants killed (mutants.yaml): fails error   bad-mutants        x/mutation/mutants.yaml: holds no mutants" {
		t.Errorf("planRoot with an empty list gave %q", got[len(got)-2])
	}
}

func TestReadMutants(t *testing.T) {
	bad := func(why string) string { return errorLine("bad-mutants", "m.yaml", why) }
	for _, c := range []struct {
		data     string
		err      error
		mutants  []mutant
		problems []string
	}{
		{data: "- name: a\n  file: src/./x.py\n  find: |-\n    one\n      two\n  replace: \"\"\n",
			mutants: []mutant{{name: "a", file: "src/x.py", find: "one\n  two", replace: ""}}},
		{err: errors.New("Is a directory"), problems: []string{bad("cannot be read: Is a directory")}},
		{data: "", problems: []string{bad("holds no mutants")}},
		{data: "# nothing yet\n", problems: []string{bad("holds no mutants")}},
		{data: "~\n", problems: []string{bad("holds no mutants")}},
		{data: "[]\n", problems: []string{bad("holds no mutants")}},
		{data: "name: a\n", problems: []string{bad("is not a list of mutants")}},
		{data: "- [\n", problems: []string{bad("is not YAML: go-yaml load error in parser (while parsing a flow node) at L2.C1: did not find expected node content")}},
		{data: "- {name: a, name: b, file: src/x, find: x, replace: y}\n", problems: []string{bad(`is not YAML: key "name" is given twice in one mapping, on line 1`)}},
		{data: "- {name: a, file: src/x, find: yes, replace: y}\n", problems: []string{bad("mutant 1 (a): find is not text")}},
		{data: "- {name: a, file: src/x, find: x, replace: y}\n---\n- {}\n", problems: []string{bad("is not YAML: expected a single document in the stream")}},
		{data: "- {name: a, file: /src/x, find: 1, replace: y}\n", problems: []string{bad("mutant 1 (a): find is not text"), bad("mutant 1 (a): file /src/x is not under src/")}},
		{data: "- {name: '', file: src/x, find: x}\n", problems: []string{bad("mutant 1: no replace"), bad("mutant 1: name is empty")}},
	} {
		mutants, problems := readMutants(pieceFile{shown: "m.yaml", data: []byte(c.data), err: c.err})
		if !reflect.DeepEqual(mutants, c.mutants) || !reflect.DeepEqual(problems, c.problems) {
			t.Errorf("readMutants(%q) = %q, %q; want %q, %q", c.data, mutants, problems, c.mutants, c.problems)
		}
	}
}

func TestMutantVerdicts(t *testing.T) {
	m := mutant{name: "m", file: "src/a.py", find: "x = 1", replace: "x = 2"}
	if got, why := apply("a\nx = 1\nb", m); got != "a\nx = 2\nb" || why != "" {
		t.Errorf("apply gave %q, %q", got, why)
	}
	if _, why := apply("x = 1; x = 1", m); why != "its find text occurs 2 times in src/a.py, not once" {
		t.Errorf("apply on two gave %q", why)
	}

	passed := ran{name: "content checks", out: "error   not shown\n"}
	conform := ran{name: "lamp: code conforms to spine", failed: true, out: "info    coverage   x\n\nerror   diverges           lit/press : no\n"}
	checks := ran{name: "content checks", failed: true, out: "error   check-failed   y\n"}
	if line := oracleFails("m.yaml", []ran{passed}); line != "" {
		t.Errorf("oracleFails on passing steps gave %q", line)
	}
	if line := oracleFails("m.yaml", []ran{conform, checks}); line != errorLine("oracle-fails", "m.yaml", "on the code as it is, lamp: code conforms to spine, content checks failed; first: error diverges lit/press : no") {
		t.Errorf("oracleFails gave %q", line)
	}
	if line, isError := verdictOf("m", []ran{passed}); isError != true || line != "error   mutant-survived    m: no part of the oracle noticed" {
		t.Errorf("verdictOf a survivor gave %q, %v", line, isError)
	}
	if line, isError := verdictOf("m", []ran{conform, checks}); isError || line != "info    mutant-killed      m: caught by lamp: code conforms to spine, content checks; first: error diverges lit/press : no" {
		t.Errorf("verdictOf a killed mutant gave %q, %v", line, isError)
	}
	if line, _ := verdictOf("m", []ran{{name: "s", failed: true, out: "info    only\nRunning ExUnit with seed: 1\n  1) test x\n"}}); line != "info    mutant-killed      m: caught by s" {
		t.Errorf("verdictOf with no problem line gave %q", line)
	}
	if staleLine("m", "gone") != errorLine("mutant-stale", "m", "gone") || tally(1, 2) != "-- 1 errors, 2 mutants" {
		t.Errorf("staleLine or tally gave %q, %q", staleLine("m", "gone"), tally(1, 2))
	}
}
