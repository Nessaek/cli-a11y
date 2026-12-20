// Package report renders an audit.
//
// This tool would have no standing if its own output failed the rules it
// enforces, so: colour only ever reinforces a word that already says the same
// thing, NO_COLOR and TERM=dumb are honoured, nothing is dimmed, nothing is
// redrawn in place, and everything wraps to the real terminal width.
package report

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/Nessaek/cli-a11y/internal/ansi"
	"github.com/Nessaek/cli-a11y/internal/check"
	"github.com/Nessaek/cli-a11y/internal/probe"
)

// Dimension titles, in the order they are shown.
var dimensions = []struct{ key, title string }{
	{check.Vision, "Vision and screen readers"},
	{check.Motor, "Interaction and input"},
	{check.Clarity, "Comprehension"},
	{check.Dialogue, "Interactive dialogue"},
}

var severityOrder = []check.Severity{check.Critical, check.Serious, check.Moderate, check.Minor}

// Result is a finished audit.
type Result struct {
	Target   probe.Target
	Findings []check.Finding
	Meta     probe.Meta
	PTY      bool
}

// Options controls rendering.
type Options struct {
	Colour *bool // nil means decide from the environment
	Quiet  bool
	Width  int
}

// Score is the audit score out of 100.
func Score(fs []check.Finding) int {
	penalty := 0
	for _, f := range fs {
		if f.Failed() {
			penalty += f.Sev().Weight()
		}
	}
	return max(0, 100-penalty)
}

// Grade puts a score in words.
func Grade(n int) string {
	switch {
	case n >= 90:
		return "good"
	case n >= 70:
		return "workable, with gaps"
	case n >= 45:
		return "hard going"
	default:
		return "largely unusable"
	}
}

// Counts tallies findings by outcome.
type Counts struct {
	Critical, Serious, Moderate, Minor, Pass, Skip int
}

// Summarise counts the findings.
func Summarise(fs []check.Finding) Counts {
	var c Counts
	for _, f := range fs {
		switch {
		case f.Passed():
			c.Pass++
		case !f.Failed():
			c.Skip++
		default:
			switch f.Sev() {
			case check.Critical:
				c.Critical++
			case check.Serious:
				c.Serious++
			case check.Moderate:
				c.Moderate++
			case check.Minor:
				c.Minor++
			}
		}
	}
	return c
}

// ShouldFail reports whether anything reaches the threshold that fails a build.
func ShouldFail(fs []check.Finding, level check.Severity) bool {
	if level == check.None {
		return false
	}
	for _, f := range fs {
		if f.Failed() && f.Sev() <= level {
			return true
		}
	}
	return false
}

// The badge palette. A foreground alone is at the mercy of the terminal's
// background: ANSI yellow is 15:1 on a dark terminal and 1.1:1 on a light one,
// so a report that merely coloured its labels was unreadable for half its
// readers. Setting a foreground and a background together fixes the pair, and
// with it the contrast, whatever theme the reader has. Both pairs below clear
// WCAG AA by a wide margin, and the word inside each badge carries the meaning
// on its own.
const (
	fgBlack  = "30"
	fgWhite  = "97"
	bgRed    = "41" // white on red, 5.8:1
	bgYellow = "43" // black on yellow, 12.3:1
)

type styler struct{ on bool }

func (s styler) bold(v string) string {
	if !s.on {
		return v
	}
	return "\x1b[1m" + v + "\x1b[0m"
}

func (s styler) badge(fg, bg, v string) string {
	if !s.on {
		return v
	}
	return "\x1b[" + fg + ";" + bg + "m" + v + "\x1b[0m"
}

// Deliberately no dim helper, and no bare foreground colour. Faint text and
// theme-dependent colour are both things this tool reports as faults; it has no
// business using either.

func colourEnabled(o Options) bool {
	if o.Colour != nil {
		return *o.Colour
	}
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	fi, err := os.Stdout.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

// visibleWidth is the number of columns a string occupies. Escape sequences
// occupy none, so measuring raw bytes wraps a styled line early — which made
// the report's own layout change depending on whether colour was switched on.
func visibleWidth(s string) int {
	return len([]rune(ansi.Strip(s)))
}

func wrapText(text string, width int, indent string) []string {
	var out []string
	for _, para := range strings.Split(text, "\n") {
		line := indent
		for _, word := range strings.Fields(para) {
			switch {
			case visibleWidth(line) > len(indent) && visibleWidth(line)+1+visibleWidth(word) > width:
				out = append(out, line)
				line = indent + word
			case visibleWidth(line) > len(indent):
				line += " " + word
			default:
				line = indent + word
			}
		}
		out = append(out, line)
	}
	return out
}

// Render produces the terminal report.
func Render(r Result, o Options) string {
	c := styler{colourEnabled(o)}
	width := o.Width
	if width == 0 {
		width = 80
	}
	width = max(40, min(width, 100))

	counts := Summarise(r.Findings)
	total := Score(r.Findings)
	// The badge is padded on the outside, so the severity column lines up
	// without a ragged block of background colour trailing each word.
	label := func(word, fg, bg string) string {
		return c.badge(fg, bg, word) + strings.Repeat(" ", max(0, 8-len(word)))
	}
	labels := map[check.Severity]string{
		check.Critical: label("CRITICAL", fgWhite, bgRed),
		check.Serious:  label("SERIOUS", fgWhite, bgRed),
		check.Moderate: label("MODERATE", fgBlack, bgYellow),
		check.Minor:    label("MINOR", fgBlack, bgYellow),
	}

	var b strings.Builder
	line := func(s string) { b.WriteString(s + "\n") }
	lines := func(ss []string) {
		for _, s := range ss {
			line(s)
		}
	}

	target := strings.TrimSpace(r.Target.Cmd + " " + strings.Join(r.Target.Args, " "))
	line("")
	line(c.bold("Accessibility report for: " + target))
	line("")
	line(fmt.Sprintf("Score %s — %s", c.bold(fmt.Sprintf("%d/100", total)), Grade(total)))
	line(fmt.Sprintf("%d critical, %d serious, %d moderate, %d minor, %d passed, %d not applicable",
		counts.Critical, counts.Serious, counts.Moderate, counts.Minor, counts.Pass, counts.Skip))
	if !r.PTY {
		line("")
		lines(wrapText("Note: no pseudo-terminal could be opened, so every terminal probe was skipped. "+
			"Only piped behaviour was graded, which misses most colour and animation faults.", width, ""))
	}

	for _, d := range dimensions {
		var group []check.Finding
		for _, f := range r.Findings {
			if f.Dimension == d.key {
				group = append(group, f)
			}
		}
		if len(group) == 0 {
			continue
		}
		failed, judged := 0, 0
		for _, f := range group {
			if f.Failed() {
				failed++
			}
			if f.Failed() || f.Passed() {
				judged++
			}
		}
		line("")
		// A score of 100 against nothing judged would be the same lie as a
		// pass for a probe that never ran.
		switch {
		case judged == 0:
			line(c.bold(d.title) + fmt.Sprintf("  —  not checked (%d rules, none could be judged)", len(group)))
		case judged < len(group):
			line(c.bold(d.title) + fmt.Sprintf("  —  %d of %d checks failed, %d not checked, score %d/100",
				failed, judged, len(group)-judged, Score(group)))
		default:
			line(c.bold(d.title) + fmt.Sprintf("  —  %d of %d checks failed, score %d/100", failed, len(group), Score(group)))
		}
		line(strings.Repeat("-", min(width, 72)))

		var ordered []check.Finding
		for _, sev := range severityOrder {
			for _, f := range group {
				if f.Failed() && f.Sev() == sev {
					ordered = append(ordered, f)
				}
			}
		}
		if !o.Quiet {
			for _, f := range group {
				if !f.Failed() {
					ordered = append(ordered, f)
				}
			}
		}

		separated := false
		for _, f := range ordered {
			if f.Failed() {
				line("")
				line(fmt.Sprintf("%s  %s  [%s]", labels[f.Sev()], c.bold(f.Title), f.ID))
				lines(wrapText(f.Detail, width, "          "))
				for _, e := range f.Evidence {
					lines(wrapText("· "+e, width, "          "))
				}
				if f.Remedy != "" {
					lines(wrapText(c.bold("Fix:")+" "+f.Remedy, width, "          "))
				}
				continue
			}
			// One blank line separates the failures from the roll-call of what
			// passed, so the two never run together when read aloud.
			if !separated {
				line("")
				separated = true
			}
			if f.Passed() {
				line(c.bold("PASS") + "      " + f.Title)
				continue
			}
			wrapped := wrapText(f.Title+" — "+f.Detail, width-10, "")
			line("N/A       " + wrapped[0])
			for _, w := range wrapped[1:] {
				line("          " + w)
			}
		}
	}

	line("")
	return b.String()
}

type jsonReport struct {
	Target     map[string]any            `json:"target"`
	Score      int                       `json:"score"`
	Grade      string                    `json:"grade"`
	Counts     Counts                    `json:"counts"`
	Dimensions map[string]map[string]int `json:"dimensions"`
	Meta       map[string]any            `json:"meta"`
	Findings   []check.Finding           `json:"findings"`
}

// JSON renders the machine-readable report.
func JSON(r Result) (string, error) {
	dims := map[string]map[string]int{}
	for _, d := range dimensions {
		var group []check.Finding
		failed := 0
		for _, f := range r.Findings {
			if f.Dimension == d.key {
				group = append(group, f)
				if f.Failed() {
					failed++
				}
			}
		}
		// A dimension nothing ran in is left out rather than reported as a
		// perfect score against no checks.
		if len(group) == 0 {
			continue
		}
		judged := 0
		for _, f := range group {
			if f.Failed() || f.Passed() {
				judged++
			}
		}
		dim := map[string]int{"checks": len(group), "failed": failed,
			"judged": judged, "skipped": len(group) - judged}
		// Only scored where something was actually judged.
		if judged > 0 {
			dim["score"] = Score(group)
		}
		dims[d.key] = dim
	}
	out := jsonReport{
		Target:     map[string]any{"cmd": r.Target.Cmd, "args": r.Target.Args},
		Score:      Score(r.Findings),
		Grade:      Grade(Score(r.Findings)),
		Counts:     Summarise(r.Findings),
		Dimensions: dims,
		Meta: map[string]any{
			"pty":        r.PTY,
			"probes":     r.Meta.ProbeCount,
			"durationMs": r.Meta.Duration.Milliseconds(),
		},
		Findings: r.Findings,
	}
	b, err := json.MarshalIndent(out, "", "  ")
	return string(b), err
}
