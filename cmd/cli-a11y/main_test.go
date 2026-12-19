package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/Nessaek/cli-a11y/internal/ansi"
)

// End-to-end tests of the binary itself: exit codes, JSON, and whether the tool
// survives its own rules.

var (
	bin      string
	badBin   string
	goodBin  string
	buildDir string
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "cli-a11y-e2e")
	if err != nil {
		panic(err)
	}
	buildDir = dir
	build := func(name, pkg string) string {
		out := filepath.Join(dir, name)
		if b, err := exec.Command("go", "build", "-o", out, pkg).CombinedOutput(); err != nil {
			panic(string(b))
		}
		return out
	}
	bin = build("cli-a11y", "github.com/Nessaek/cli-a11y/cmd/cli-a11y")
	badBin = build("bad", "github.com/Nessaek/cli-a11y/internal/fixture/bad")
	goodBin = build("good", "github.com/Nessaek/cli-a11y/internal/fixture/good")

	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func run(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	var out, errBuf strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	err := cmd.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("running cli-a11y: %v", err)
	}
	return out.String(), errBuf.String(), code
}

func TestExitsNonZeroOnFindings(t *testing.T) {
	_, _, code := run(t, "--no-color", "--timeout", "2s", "--", badBin)
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
}

func TestFailOnNoneAlwaysExitsZero(t *testing.T) {
	_, _, code := run(t, "--no-color", "--fail-on", "none", "--timeout", "2s", "--", badBin)
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
}

func TestGoodFixtureIsNotFlaggedAsSerious(t *testing.T) {
	out, _, code := run(t, "--no-color", "--timeout", "2s", "--", goodBin)
	if code != 0 {
		t.Errorf("exit code = %d, want 0.\n%s", code, out)
	}
}

func TestJSONIsValidAndComplete(t *testing.T) {
	out, _, _ := run(t, "--json", "--timeout", "2s", "--", goodBin)
	var parsed struct {
		Score    int `json:"score"`
		Findings []struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"findings"`
	}
	if err := json.Unmarshal([]byte(out), &parsed); err != nil {
		t.Fatalf("stdout was not JSON: %v\n%s", err, out)
	}
	if len(parsed.Findings) < 20 {
		t.Errorf("only %d findings", len(parsed.Findings))
	}
	for _, f := range parsed.Findings {
		if f.ID == "" || f.Status == "" {
			t.Errorf("finding with empty id or status: %+v", f)
		}
	}
}

func TestUnrunnableTargetExitsTwo(t *testing.T) {
	_, errOut, code := run(t, "--timeout", "2s", "--", "definitely-not-a-real-binary-xyz")
	if code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
	if !strings.Contains(errOut, "could not run") {
		t.Errorf("stderr did not explain the failure: %q", errOut)
	}
}

func TestUnknownOptionExitsTwo(t *testing.T) {
	if _, _, code := run(t, "--nope", "--", "echo"); code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
}

func TestNoCommandExitsTwo(t *testing.T) {
	if _, _, code := run(t); code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
}

// The report must obey the rules it enforces: no colour when it is switched
// off, and nothing that reads as styling.
func TestReportHonoursNoColor(t *testing.T) {
	out, _, _ := run(t, "--no-color", "--timeout", "2s", "--", goodBin)
	if strings.Contains(out, "\x1b[") {
		t.Error("report emitted escape sequences with --no-color")
	}
}

// The sharpest test there is: point the tool at itself.
func TestToolPassesItsOwnAudit(t *testing.T) {
	out, _, code := run(t, "--no-color", "--fail-on", "serious", "--timeout", "4s", "--", bin)
	if code != 0 {
		t.Errorf("cli-a11y failed its own checks (exit %d):\n%s", code, out)
	}
}

// The report is held to the rule it enforces on everyone else.
//
// A foreground colour on its own is at the mercy of the terminal's background,
// and this report used to set several: ANSI yellow reads at 15:1 on a dark
// terminal and 1.1:1 on a light one. So every colour it emits must now come as
// a foreground and background together, which fixes the contrast whatever theme
// the reader has, and every such pair must clear WCAG AA.
func TestReportObeysItsOwnContrastRule(t *testing.T) {
	out, _, _ := run(t, "--color", "--timeout", "2s", "--", badBin)

	styled := 0
	for _, r := range ansi.Parse(out).Runs {
		if strings.TrimSpace(r.Text) == "" {
			continue
		}
		where := strconv.Quote(ansi.Strip(r.Text))

		if r.Style.Dim {
			t.Errorf("faint text at %s: the report flags this as a fault in others", where)
		}
		switch {
		case r.Style.FG != nil && r.Style.BG == nil:
			t.Errorf("foreground with no background at %s (%s): unreadable on a terminal themed the other way",
				where, ansi.Describe(*r.Style.FG))
		case r.Style.BG != nil && r.Style.FG == nil:
			t.Errorf("background with no foreground at %s: the text colour is whatever the theme supplies", where)
		case r.Style.FG != nil && r.Style.BG != nil:
			styled++
			if got := ansi.Contrast(*r.Style.FG, *r.Style.BG); got < 4.5 {
				t.Errorf("%s is %.2f:1 (%s on %s), below WCAG AA",
					where, got, ansi.Describe(*r.Style.FG), ansi.Describe(*r.Style.BG))
			}
		}
	}

	if styled == 0 {
		t.Fatal("no colour pairs found; --color did not take effect, so this proved nothing")
	}
}

// Colour is only ever an accent: every coloured run must be a word that already
// says what the colour says, so stripping it loses nothing.
func TestColourOnlyEverWrapsAStatusWord(t *testing.T) {
	out, _, _ := run(t, "--color", "--timeout", "2s", "--", badBin)
	allowed := map[string]bool{"CRITICAL": true, "SERIOUS": true, "MODERATE": true, "MINOR": true}

	for _, r := range ansi.Parse(out).Runs {
		if r.Style.BG == nil || strings.TrimSpace(r.Text) == "" {
			continue
		}
		if word := strings.TrimSpace(r.Text); !allowed[word] {
			t.Errorf("colour carries meaning at %q, which is not a status word", word)
		}
	}
}
