package check

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/Nessaek/cli-a11y/internal/ansi"
	"github.com/Nessaek/cli-a11y/internal/probe"
	"github.com/Nessaek/cli-a11y/internal/run"
)

// Dialogue rules judge an interactive flow as it is answered.
//
// Everything else in this tool watches a program; these have a conversation
// with one. That is the only way to reach the faults that exist between a
// question and its answer: whether typing is visible, whether the question is
// repainted on every keystroke, whether there is a cursor to aim at. None of
// them run without a script, because nothing is typed into a running program
// on a guess.
func dialogueChecks(s *probe.Set) []Finding {
	if s.Meta.ScriptSize == 0 {
		return nil
	}
	p := s.Get("dialogue")
	if !p.OK() {
		return []Finding{skip("D-DIALOGUE", Dialogue, "Interactive dialogue",
			"Not checked: the scripted run could not be started.")}
	}

	var out []Finding
	out = append(out, checkScriptCompleted(p, s))
	// A dialogue that stopped early has too little to judge, and the turns it
	// did produce were answers to questions the script may have misread.
	if !completed(p) {
		for _, id := range []string{"D-ECHO", "D-KEYSTROKE-REDRAW", "D-CURSOR", "D-DEFAULT", "D-STEP"} {
			out = append(out, skip(id, Dialogue, dialogueTitles[id],
				"Not checked: the dialogue stopped before the script finished, so there is no complete exchange to judge."))
		}
		return out
	}
	out = append(out,
		checkEcho(p),
		checkKeystrokeRedraw(p),
		checkCursorVisible(p),
		checkPromptDefaults(p),
		checkStepIndicator(p),
		checkDialogueOnDumbTerminal(s, p),
	)
	return out
}

var dialogueTitles = map[string]string{
	"D-ECHO":             "Typed answers are visible",
	"D-KEYSTROKE-REDRAW": "Prompt redrawn per keystroke",
	"D-CURSOR":           "Cursor marks where input goes",
	"D-DEFAULT":          "Prompts state their default",
	"D-STEP":             "Progress through a multi-step flow",
	"D-DIALOGUE-DUMB":    "Dialogue on a plain terminal",
	"D-SCRIPT-COMPLETED": "The script ran to the end",
	"D-DIALOGUE":         "Interactive dialogue",
}

// completed reports whether every scripted step happened.
func completed(p *run.Result) bool {
	if len(p.Turns) == 0 {
		return false
	}
	for _, t := range p.Turns {
		if !t.Matched {
			return false
		}
	}
	return true
}

// typedTurns are the steps that put something on the terminal.
func typedTurns(p *run.Result) []int {
	var idx []int
	for i, t := range p.Turns {
		if t.Kind != "expect" {
			idx = append(idx, i)
		}
	}
	return idx
}

// promptBefore is the question a step was answering: the last thing said
// before it, as a reader would see it.
func promptBefore(p *run.Result, i int) string {
	var b strings.Builder
	for _, t := range p.Turns[:i] {
		b.WriteString(t.Output)
	}
	lines := visibleLines(b.String())
	for j := len(lines) - 1; j >= 0; j-- {
		if strings.TrimSpace(lines[j]) != "" {
			return strings.TrimSpace(lines[j])
		}
	}
	return ""
}

// before is everything the program had printed when a step began.
func before(p *run.Result, i int) string {
	var b strings.Builder
	for _, t := range p.Turns[:i] {
		b.WriteString(t.Output)
	}
	return b.String()
}

// A prompt that hides what is typed is doing its job if it asked for a secret.
var secretPrompt = regexp.MustCompile(`(?i)\b(password|passphrase|secret|token|api[ -]?key|pin|credential)s?\b`)

// --------------------------------------------------------------- the rules

func checkScriptCompleted(p *run.Result, s *probe.Set) Finding {
	if completed(p) {
		return pass("D-SCRIPT-COMPLETED", Dialogue, dialogueTitles["D-SCRIPT-COMPLETED"],
			fmt.Sprintf("All %d scripted steps were reached.", len(p.Turns)))
	}
	var stopped run.Turn
	for _, t := range p.Turns {
		if !t.Matched {
			stopped = t
			break
		}
	}
	tail := excerpt(lastLines(visibleText(p.Raw), 2), 110)
	// Deliberately not a failure. From here a prompt that never came and a
	// script that spelled it differently look identical, and scoring the
	// target down for the tool's own misreading would be the worse mistake.
	return skip("D-SCRIPT-COMPLETED", Dialogue, "The script did not run to the end",
		fmt.Sprintf("The dialogue stopped at line %d of the script, waiting for %q, which never appeared. "+
			"Either the program does not ask that, or it words it differently — check the wording against "+
			"what was on screen: %q. Nothing was typed after this point, and the rest of the dialogue rules "+
			"were not judged.", stopped.Line, stopped.Text, tail))
}

func checkEcho(p *run.Result) Finding {
	var silent []string
	checked := 0
	for _, i := range typedTurns(p) {
		t := p.Turns[i]
		if t.Kind == "key" || len(t.Text) < 2 {
			continue // a single keystroke is not something you read back
		}
		prompt := promptBefore(p, i)
		if secretPrompt.MatchString(prompt) {
			continue // not showing a password is the correct behaviour
		}
		checked++
		if strings.Contains(visibleText(t.Output), t.Text) {
			continue
		}
		silent = append(silent, fmt.Sprintf("%q answered %q, and the answer never appeared on screen",
			excerpt(prompt, 50), t.Text))
	}
	if checked == 0 {
		return skip("D-ECHO", Dialogue, dialogueTitles["D-ECHO"],
			"Not checked: the script typed nothing long enough to read back.")
	}
	if len(silent) == 0 {
		return pass("D-ECHO", Dialogue, dialogueTitles["D-ECHO"],
			fmt.Sprintf("Every one of the %d answers typed appeared on screen.", checked))
	}
	return fail("D-ECHO", Dialogue, "Typed answers are never shown", Serious,
		"Text typed at a prompt does not appear on screen, and the prompt is not asking for a secret. "+
			"Nothing confirms what was entered: a screen reader has nothing to announce, a magnifier user "+
			"has nothing to check, and a typing mistake is invisible until it is submitted.",
		silent,
		"Leave the terminal's own echo on, or draw the text as it is typed. Hide it only for secrets, and say so.")
}

func checkKeystrokeRedraw(p *run.Result) Finding {
	var noisy []string
	worst := 0
	for _, i := range typedTurns(p) {
		t := p.Turns[i]
		chars := len([]rune(t.Text))
		if t.Kind == "key" || chars < 3 {
			continue
		}
		n := repaints(t.Output)
		if n > worst {
			worst = n
		}
		if n >= chars {
			noisy = append(noisy, fmt.Sprintf("%q: %d characters typed, %d repaints of the line",
				excerpt(promptBefore(p, i), 40), chars, n))
		}
	}
	if len(noisy) == 0 {
		return pass("D-KEYSTROKE-REDRAW", Dialogue, "Prompts are not repainted per keystroke",
			fmt.Sprintf("The busiest answer caused %d repaints.", worst))
	}
	return fail("D-KEYSTROKE-REDRAW", Dialogue, "The prompt is redrawn on every keystroke", Moderate,
		"The prompt line is erased and rewritten for each character typed. A screen reader treats a "+
			"rewritten line as new text and reads the whole thing again, so typing an eight-character "+
			"answer means hearing the question eight times, and a braille display refreshes just as often.",
		noisy,
		"Let the terminal echo the character instead of redrawing the line, or redraw only the part that changed.")
}

func checkCursorVisible(p *run.Result) Finding {
	var blind []string
	for _, i := range typedTurns(p) {
		// Cursor state is cumulative, so the question is what every earlier
		// turn left behind, not what this one printed.
		c := ansi.Parse(before(p, i)).Controls
		if c.CursorHide > c.CursorShow {
			blind = append(blind, fmt.Sprintf("%q was waiting for input with the cursor hidden",
				excerpt(promptBefore(p, i), 50)))
		}
	}
	if len(blind) == 0 {
		return pass("D-CURSOR", Dialogue, dialogueTitles["D-CURSOR"],
			"The cursor was visible at every prompt.")
	}
	return fail("D-CURSOR", Dialogue, "The cursor is hidden while input is wanted", Moderate,
		"The program hides the cursor and then waits for typing. The cursor is the only thing on screen "+
			"marking where input will go, and magnifier users track it to keep the right part of the "+
			"screen in view. Hidden, there is nothing to follow and nothing to find the prompt by.",
		blind,
		"Hide the cursor only while drawing, and show it again before reading input.")
}

// What a stated default looks like. The parenthesised form has to sit at the
// end, after the colon: that is how readline, git and npm write it ("package
// name: (demo)"), and anchoring it there keeps a parenthetical aside in the
// middle of a question — "Continue (this removes the old one)?" — from being
// read as an answer.
var hasDefault = regexp.MustCompile(`(?i)\[[^\]]+\]|[:>?]\s*\([^)]*\)\s*$|\bdefaults? to\b|\by ?/ ?n\b`)

func checkPromptDefaults(p *run.Result) Finding {
	var bare []string
	prompts := 0
	for _, i := range typedTurns(p) {
		if p.Turns[i].Kind == "key" {
			continue
		}
		prompt := promptBefore(p, i)
		if prompt == "" {
			continue
		}
		prompts++
		if !hasDefault.MatchString(prompt) {
			bare = append(bare, excerpt(prompt, 70))
		}
	}
	if prompts == 0 {
		return skip("D-DEFAULT", Dialogue, dialogueTitles["D-DEFAULT"],
			"Not checked: no prompts were identified.")
	}
	if len(bare) == 0 {
		return pass("D-DEFAULT", Dialogue, "Prompts say what the default is",
			fmt.Sprintf("All %d prompts show what Return alone will do.", prompts))
	}
	return fail("D-DEFAULT", Dialogue, "Prompts do not say what Return will do", Minor,
		fmt.Sprintf("%d of %d prompts show no default, so pressing Return there is a guess. That costs most "+
			"where going back is hardest: switch access and voice control make every keystroke expensive, "+
			"so a wrong guess is not a quick correction. An empty default counts — \"skip this\" and "+
			"\"you must answer\" look the same.", len(bare), prompts),
		bare,
		"Show the default in the prompt, as in \"Continue? [Y/n]\" or \"Name [demo]:\".")
}

var stepMarker = regexp.MustCompile(`(?i)\bstep \d+\b|\b\d+ ?(?:of|/) ?\d+\b|\(\d+/\d+\)`)

func checkStepIndicator(p *run.Result) Finding {
	prompts := 0
	for _, i := range typedTurns(p) {
		if p.Turns[i].Kind != "key" && promptBefore(p, i) != "" {
			prompts++
		}
	}
	if prompts < 3 {
		return skip("D-STEP", Dialogue, dialogueTitles["D-STEP"],
			fmt.Sprintf("Not checked: %d prompts is too short a flow to need progress.", prompts))
	}
	text := visibleText(p.Raw)
	if m := stepMarker.FindString(text); m != "" {
		return pass("D-STEP", Dialogue, "The flow says how far through it you are",
			fmt.Sprintf("%d prompts, with progress shown as %q.", prompts, m))
	}
	return fail("D-STEP", Dialogue, "A multi-step flow with no sense of progress", Minor,
		fmt.Sprintf("The dialogue asks %d questions and never says which one you are on or how many are "+
			"left. Sighted users read that from the scrollback; a screen reader user has only the question "+
			"being spoken now, and no way to tell a flow that is nearly done from one that has barely "+
			"started.", prompts),
		promptList(p, 4),
		"Number the prompts, as in \"Step 2 of 5\".")
}

func checkDialogueOnDumbTerminal(s *probe.Set, tty *run.Result) Finding {
	dumb := s.Get("dialogueDumb")
	if !dumb.OK() {
		return skip("D-DIALOGUE-DUMB", Dialogue, dialogueTitles["D-DIALOGUE-DUMB"],
			"Not checked: the TERM=dumb dialogue could not be run.")
	}
	if !completed(tty) {
		return skip("D-DIALOGUE-DUMB", Dialogue, dialogueTitles["D-DIALOGUE-DUMB"],
			"Not checked: the dialogue did not finish on a normal terminal either, so there is nothing to compare.")
	}
	if completed(dumb) {
		return pass("D-DIALOGUE-DUMB", Dialogue, "The dialogue works on a plain terminal",
			"Every prompt appeared with TERM=dumb as well.")
	}
	var stopped run.Turn
	for _, t := range dumb.Turns {
		if !t.Matched {
			stopped = t
			break
		}
	}
	return fail("D-DIALOGUE-DUMB", Dialogue, "The dialogue breaks on a plain terminal", Serious,
		"The same script completes on a normal terminal but stops with TERM=dumb. A terminal that "+
			"reports itself as dumb cannot move the cursor or draw colour, which is what Emacs shell "+
			"buffers report — the environment Emacspeak runs in. A prompt that only renders on a capable "+
			"terminal is not reachable from there at all.",
		[]string{fmt.Sprintf("stopped at script line %d, waiting for %q", stopped.Line, stopped.Text),
			fmt.Sprintf("last seen: %q", excerpt(lastLines(visibleText(dumb.Raw), 2), 90))},
		"Fall back to plain line-by-line prompting when the terminal cannot do better.")
}

// promptList names the questions that were asked, up to a limit.
func promptList(p *run.Result, limit int) []string {
	var out []string
	for _, i := range typedTurns(p) {
		if p.Turns[i].Kind == "key" {
			continue
		}
		if q := promptBefore(p, i); q != "" {
			out = append(out, excerpt(q, 60))
		}
	}
	if len(out) > limit {
		rest := len(out) - limit
		out = append(out[:limit:limit], fmt.Sprintf("…and %d more", rest))
	}
	return out
}

// --------------------------------------------------------------- helpers

// repaints counts how many times a line was wiped and written again. A
// carriage return that only ends a line is not a repaint.
func repaints(raw string) int {
	n := 0
	for i := 0; i < len(raw); i++ {
		if raw[i] == '\r' && (i+1 >= len(raw) || raw[i+1] != '\n') {
			n++
		}
	}
	return n + ansi.Parse(raw).Controls.EraseLine
}

// lastLines is the tail of some text, for showing where things stopped.
func lastLines(text string, n int) string {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	var kept []string
	for i := len(lines) - 1; i >= 0 && len(kept) < n; i-- {
		if strings.TrimSpace(lines[i]) != "" {
			kept = append([]string{lines[i]}, kept...)
		}
	}
	return strings.Join(kept, " / ")
}
