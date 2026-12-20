package check

import (
	"strings"
	"testing"
	"time"

	"github.com/Nessaek/cli-a11y/internal/probe"
	"github.com/Nessaek/cli-a11y/internal/run"
	"github.com/Nessaek/cli-a11y/internal/script"
)

// The wizard fixtures, like the others, come in a pair: one that provokes every
// dialogue rule and one that satisfies them all.

const badWizardScript = `
expect Project name
send   demo
expect Continue?
send   yes
expect Confirm
send   y
`

const goodWizardScript = `
expect Project name
send   demo
expect Use TypeScript?
send   no
expect Create it?
send   yes
`

func auditDialogue(t *testing.T, fixture, src string) map[string]Finding {
	t.Helper()
	steps, err := script.Parse(src)
	if err != nil {
		t.Fatalf("parsing the script: %v", err)
	}
	set := probe.Collect(probe.Target{Cmd: fixtures[fixture]},
		probe.Options{Timeout: 2 * time.Second, Script: steps})
	byID := map[string]Finding{}
	for _, f := range All(set) {
		byID[f.ID] = f
	}
	return byID
}

var mustFailOnBadWizard = []string{
	"D-ECHO", "D-KEYSTROKE-REDRAW", "D-CURSOR", "D-DEFAULT", "D-STEP",
	"D-DIALOGUE-DUMB",
}

var mustPassOnGoodWizard = []string{
	"D-SCRIPT-COMPLETED", "D-ECHO", "D-KEYSTROKE-REDRAW", "D-CURSOR",
	"D-DEFAULT", "D-STEP", "D-DIALOGUE-DUMB",
}

func TestDialogueRulesFailOnTheBadWizard(t *testing.T) {
	if testing.Short() {
		t.Skip("drives a real dialogue on a pty")
	}
	got := auditDialogue(t, "badwizard", badWizardScript)
	for _, id := range mustFailOnBadWizard {
		f, ok := got[id]
		if !ok {
			t.Errorf("%s: no finding at all", id)
			continue
		}
		if !f.Failed() {
			t.Errorf("%s: status %s, want fail — %s", id, f.Status, f.Detail)
		}
	}
}

func TestDialogueRulesPassOnTheGoodWizard(t *testing.T) {
	if testing.Short() {
		t.Skip("drives a real dialogue on a pty")
	}
	got := auditDialogue(t, "goodwizard", goodWizardScript)
	for _, id := range mustPassOnGoodWizard {
		f, ok := got[id]
		if !ok {
			t.Errorf("%s: no finding at all", id)
			continue
		}
		if !f.Passed() {
			t.Errorf("%s: status %s, want pass — %s", id, f.Status, f.Detail)
		}
	}
}

// Nothing is typed into a program without a script, so without one these rules
// must not appear at all — not as passes, which would claim a dialogue was
// examined, and not as skips, which would clutter every ordinary report.
func TestNoScriptMeansNoDialogueRules(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the fixtures")
	}
	for id, f := range goodAudit(t) {
		if strings.HasPrefix(id, "D-") {
			t.Errorf("%s appeared without a script (status %s)", id, f.Status)
		}
		if f.Dimension == Dialogue {
			t.Errorf("%s is in the dialogue dimension without a script", id)
		}
	}
}

// A script that does not match the program it is pointed at is the tool's
// mistake, not the target's. From the outside a prompt that never came and a
// prompt worded differently are the same observation, so nothing may be scored
// against the target on the strength of it.
func TestAMismatchedScriptIsNotTheTargetsFault(t *testing.T) {
	if testing.Short() {
		t.Skip("drives a real dialogue on a pty")
	}
	got := auditDialogue(t, "goodwizard", "expect Project name\nsend demo\nexpect No such prompt as this\nsend x\n")
	for id, f := range got {
		if strings.HasPrefix(id, "D-") && f.Failed() {
			t.Errorf("%s failed on a script that did not match: %s", id, f.Detail)
		}
	}
	if f, ok := got["D-SCRIPT-COMPLETED"]; !ok {
		t.Error("nothing reported that the script did not finish")
	} else if f.Passed() {
		t.Error("D-SCRIPT-COMPLETED passed even though the script stopped early")
	} else if !strings.Contains(f.Detail, "No such prompt as this") {
		t.Errorf("the report does not say which step stopped it: %s", f.Detail)
	}
}

// ------------------------------------------------------- rules without a pty

// Hiding a password is the correct behaviour, so the echo rule has to read the
// prompt before judging the silence.
func TestASecretPromptMayHideWhatIsTyped(t *testing.T) {
	secret := &run.Result{Turns: []run.Turn{
		{Kind: "expect", Text: "Password", Matched: true, Output: "Password: "},
		{Kind: "send", Text: "not-a-real-secret", Matched: true, Output: "\r\nDone\r\n"},
	}}
	if f := checkEcho(secret); f.Failed() {
		t.Errorf("a password prompt was marked down for not echoing: %s", f.Detail)
	}

	ordinary := &run.Result{Turns: []run.Turn{
		{Kind: "expect", Text: "Project name", Matched: true, Output: "Project name: "},
		{Kind: "send", Text: "demo", Matched: true, Output: "\r\nDone\r\n"},
	}}
	if f := checkEcho(ordinary); !f.Failed() {
		t.Errorf("an ordinary prompt that showed nothing was let through: %s", f.Detail)
	}
}

// A carriage return that ends a line is not a repaint. Counting it as one would
// make every well-behaved prompt look like it was redrawing itself.
func TestRepaintsIgnoreLineEndings(t *testing.T) {
	for _, c := range []struct {
		name string
		raw  string
		want int
	}{
		{"plain lines", "yes\r\n  Use TypeScript?: yes\r\nStep 3 of 3: ", 0},
		{"bare returns", "\rName: a\rName: ab", 2},
		{"erase line", "\r\x1b[2KName: a\r\x1b[2KName: ab", 4},
		{"nothing", "Name: ", 0},
	} {
		if got := repaints(c.raw); got != c.want {
			t.Errorf("%s: got %d repaints, want %d", c.name, got, c.want)
		}
	}
}

// Prompts state a default in more than one convention, and npm init was the
// case that proved it: "package name: (demo)" is readline's form, and reading
// only "[demo]" marked a tool down for something it had actually done.
func TestDefaultsAreRecognisedInEveryCommonForm(t *testing.T) {
	for _, c := range []struct {
		prompt string
		want   bool
	}{
		{"package name: (npmtest)", true},
		{"version: (1.0.0)", true},
		{"license: (ISC)", true},
		{"Name [demo]:", true},
		{"Continue? [Y/n]", true},
		{"Continue? (y/n)", true},
		{"Step 1 of 3 — Project name [demo]:", true},
		{"Pick one > (first)", true},
		{"defaults to main", true},
		{"description:", false},
		{"test command:", false},
		{"Project name:", false},
		{"Confirm:", false},
		// A parenthetical warning in the middle of a question is not an answer
		// to it.
		{"Continue (this removes the old one)?", false},
	} {
		if got := hasDefault.MatchString(c.prompt); got != c.want {
			t.Errorf("%q: default detected = %v, want %v", c.prompt, got, c.want)
		}
	}
}
