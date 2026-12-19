package report

import (
	"strings"
	"testing"

	"github.com/Nessaek/cli-a11y/internal/ansi"
)

// Escape sequences occupy no columns. Measuring raw bytes wrapped a styled line
// early, so the report's own layout changed depending on whether colour was on.
func TestWrappingMeasuresVisibleWidthNotBytes(t *testing.T) {
	const indent = "    "
	plain := wrapText("Fix: gate colour on isatty so redirected output stays clean", 40, indent)

	c := styler{on: true}
	styled := wrapText(c.bold("Fix:")+" gate colour on isatty so redirected output stays clean", 40, indent)

	if len(styled) != len(plain) {
		t.Fatalf("styled text wrapped to %d lines, plain to %d", len(styled), len(plain))
	}
	for i := range plain {
		if got := ansi.Strip(styled[i]); got != plain[i] {
			t.Errorf("line %d:\n styled %q\n plain  %q", i, got, plain[i])
		}
	}
}

func TestWrappingKeepsEveryLineWithinTheWidth(t *testing.T) {
	const width = 40
	for _, line := range wrapText(strings.Repeat("alpha beta gamma delta ", 6), width, "  ") {
		if w := visibleWidth(line); w > width {
			t.Errorf("line of %d columns exceeds %d: %q", w, width, line)
		}
	}
}

// Severity badges set a foreground and a background together, so their contrast
// holds whatever theme the reader has.
func TestBadgePalettePassesWCAGAA(t *testing.T) {
	cases := []struct{ name, fg, bg string }{
		{"critical and serious", fgWhite, bgRed},
		{"moderate and minor", fgBlack, bgYellow},
	}
	c := styler{on: true}
	for _, tc := range cases {
		runs := ansi.Parse(c.badge(tc.fg, tc.bg, "LABEL")).Runs
		if len(runs) != 1 || runs[0].Style.FG == nil || runs[0].Style.BG == nil {
			t.Fatalf("%s: badge did not set both a foreground and a background", tc.name)
		}
		if got := ansi.Contrast(*runs[0].Style.FG, *runs[0].Style.BG); got < 4.5 {
			t.Errorf("%s: %.2f:1, below WCAG AA", tc.name, got)
		}
	}
}

func TestStylerEmitsNothingWhenColourIsOff(t *testing.T) {
	c := styler{on: false}
	for _, got := range []string{c.bold("x"), c.badge(fgWhite, bgRed, "x")} {
		if got != "x" {
			t.Errorf("got %q, want %q", got, "x")
		}
	}
}
