package script

import (
	"strings"
	"testing"
)

func TestParseReadsAWholeScript(t *testing.T) {
	steps, err := Parse(`
# a comment, and a blank line above

expect Project name:
send   demo
type   partial
key    Down
send
`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []Step{
		{Expect, "Project name:", 4},
		{Send, "demo", 5},
		{Type, "partial", 6},
		{Key, "Down", 7},
		// "send" with nothing after it is a bare Return, which is how a script
		// accepts whatever the default is.
		{Send, "", 8},
	}
	if len(steps) != len(want) {
		t.Fatalf("got %d steps, want %d: %+v", len(steps), len(want), steps)
	}
	for i := range want {
		if steps[i] != want[i] {
			t.Errorf("step %d: got %+v, want %+v", i, steps[i], want[i])
		}
	}
}

// The line number is the whole value of a parse error: without it the writer
// has to find the mistake themselves.
func TestParseErrorsNameTheLineAndTheFix(t *testing.T) {
	for _, c := range []struct {
		name, src string
		wants     []string
	}{
		{"unknown verb", "expect x\nshout hello\n", []string{"line 2", "expect, send, type or key"}},
		{"unknown key", "key Meta\n", []string{"line 1", "not a key name", "backspace"}},
		{"expect with nothing to wait for", "expect\n", []string{"line 1", "needs some text"}},
		{"type with nothing to type", "expect x\ntype\n", []string{"line 2", "needs some text"}},
		{"nothing at all", "# just a comment\n", []string{"no steps"}},
	} {
		_, err := Parse(c.src)
		if err == nil {
			t.Errorf("%s: parsed without error", c.name)
			continue
		}
		for _, want := range c.wants {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: error %q does not mention %q", c.name, err, want)
			}
		}
	}
}

func TestStepsTypeWhatTheySay(t *testing.T) {
	for _, c := range []struct {
		step  Step
		want  string
		types bool
	}{
		{Step{Send, "demo", 1}, "demo\r", true},
		{Step{Send, "", 1}, "\r", true},
		{Step{Type, "ab", 1}, "ab", true},
		{Step{Key, "Enter", 1}, "\r", true},
		{Step{Key, "down", 1}, "\x1b[B", true},
		{Step{Key, "CTRL-C", 1}, "\x03", true},
		// An expect types nothing: it only waits.
		{Step{Expect, "anything", 1}, "", false},
	} {
		got, types := c.step.Bytes()
		if got != c.want || types != c.types {
			t.Errorf("%v %q: got (%q, %v), want (%q, %v)",
				c.step.Kind, c.step.Text, got, types, c.want, c.types)
		}
	}
}
