package run

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Nessaek/cli-a11y/internal/script"
)

// buildFixture compiles one of the fixture commands and returns its path.
func buildFixture(t *testing.T, name string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), name)
	cmd := exec.Command("go", "build", "-o", bin, "github.com/Nessaek/cli-a11y/internal/fixture/"+name)
	cmd.Env = os.Environ()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("building %s: %v\n%s", name, err, out)
	}
	return bin
}

func mustParse(t *testing.T, src string) []script.Step {
	t.Helper()
	steps, err := script.Parse(src)
	if err != nil {
		t.Fatalf("parsing script: %v", err)
	}
	return steps
}

// A dialogue is only worth anything if the reply is typed after the prompt
// appears. Sending everything up front would answer questions in the wrong
// order and still look like a pass.
func TestDialogueAnswersEachPromptInTurn(t *testing.T) {
	bin := buildFixture(t, "goodwizard")
	steps := mustParse(t, `
expect Project name
send   demo
expect Use TypeScript?
send   no
expect Create it?
send   yes
`)
	r := Run(bin, nil, Options{
		TTY: true, Cols: 80, Rows: 24,
		Timeout: 20 * time.Second,
		Stdin:   StdinScript, Script: steps,
	})
	if !r.OK() {
		t.Fatalf("run failed: err=%q skipped=%q", r.Err, r.Skipped)
	}
	if r.TimedOut {
		t.Fatalf("timed out; output:\n%s", r.Output)
	}
	if len(r.Turns) != len(steps) {
		t.Fatalf("got %d turns, want %d: %+v", len(r.Turns), len(steps), r.Turns)
	}
	for _, turn := range r.Turns {
		if !turn.Matched {
			t.Errorf("step at line %d (%s %q) did not match", turn.Line, turn.Kind, turn.Text)
		}
	}
	if want := "name=demo typescript=no create=yes"; !strings.Contains(visible(r.Raw), want) {
		t.Errorf("the answers did not arrive in order; wanted %q in:\n%s", want, visible(r.Raw))
	}
}

// An expect that never matches must stop the script rather than type the rest
// of it into whatever the program is actually doing.
func TestDialogueStopsWhenAPromptNeverComes(t *testing.T) {
	bin := buildFixture(t, "goodwizard")
	steps := mustParse(t, `
expect Project name
send   demo
expect This prompt does not exist
send   should-never-be-typed
expect Nor does this one
`)
	r := Run(bin, nil, Options{
		TTY: true, Cols: 80, Rows: 24,
		// Short, because abandoning the script leaves the program waiting for
		// input it will never get. That wait is the point, not a delay to sit
		// through.
		Timeout:     5 * time.Second,
		StepTimeout: 1500 * time.Millisecond,
		Stdin:       StdinScript, Script: steps,
	})
	if len(r.Turns) != 3 {
		t.Fatalf("got %d turns, want 3 (two done, one failed): %+v", len(r.Turns), r.Turns)
	}
	if last := r.Turns[2]; last.Matched {
		t.Errorf("the missing prompt was reported as matched")
	}
	if strings.Contains(visible(r.Raw), "should-never-be-typed") {
		t.Errorf("kept typing after an unmatched expect:\n%s", visible(r.Raw))
	}
}

// Each turn has to carry its own output, because every dialogue rule is a
// question about one exchange rather than about the run as a whole.
func TestTurnsCarryTheirOwnOutput(t *testing.T) {
	bin := buildFixture(t, "goodwizard")
	steps := mustParse(t, `
expect Project name
send   demo
expect Use TypeScript?
send   no
expect Create it?
send   yes
`)
	r := Run(bin, nil, Options{
		TTY: true, Cols: 80, Rows: 24,
		Timeout: 20 * time.Second,
		Stdin:   StdinScript, Script: steps,
	})
	if len(r.Turns) < 4 {
		t.Fatalf("got %d turns: %+v", len(r.Turns), r.Turns)
	}
	// The reply to the first answer should hold that answer and the prompt
	// that follows it, and not the prompt that came before.
	reply := visible(r.Turns[1].Output)
	if !strings.Contains(reply, "demo") {
		t.Errorf("the first reply does not contain the answer typed:\n%s", reply)
	}
	if strings.Contains(reply, "Step 1 of 3") {
		t.Errorf("the first reply swallowed the prompt that preceded it:\n%s", reply)
	}
}
