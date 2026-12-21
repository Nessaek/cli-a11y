package check

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/Nessaek/cli-a11y/internal/probe"
)

// Checks for comprehension: help you can find your way around, errors that say
// what to do next, exit codes that mean what they claim.
//
// This is the dimension people argue is "not really accessibility". It is the
// one that decides whether someone with a cognitive disability, or reading in a
// second language, or hearing the output one line at a time through speech, can
// use the tool at all.

func clarityChecks(s *probe.Set) []Finding {
	var out []Finding
	out = append(out, checkHelpExists(s))
	out = append(out, checkHelpExit(s)...)
	out = append(out, checkHelpStream(s)...)
	out = append(out, checkErrorExit(s)...)
	out = append(out, checkErrorStream(s)...)
	out = append(out, checkErrorActionable(s)...)
	out = append(out, checkHelpStructure(s)...)
	return out
}

var (
	usageRe = regexp.MustCompile(`(?im)^\s*(usage|synopsis)\b`)
	// A synopsis in any language: "prog [options] <path>".
	placeholderRe = regexp.MustCompile(`\[[^\]]+\]|<[^>]+>`)
	// "Where to look next" takes many shapes: --help, a usage line, a spelling
	// suggestion, a documentation URL, or simply naming a help command. Matching
	// only the first few spellings punishes tools that do the right thing in
	// their own words.
	pointsOnRe = regexp.MustCompile(`(?i)--help\b|(?:^|\s)-h(?:\s|$)|usage:|did you mean|maybe you meant|\bhelp\b|https?://|for more (?:info|information|details)`)
)

func checkHelpExists(s *probe.Set) Finding {
	p := s.Get("help")
	if !p.OK() {
		p = s.Get("helpPipe")
	}
	if !p.OK() {
		return skip("C-HELP-EXISTS", Clarity, "Help is available", "The help invocation could not be run.")
	}
	m := s.Meta
	text := strings.TrimSpace(visibleText(p.Raw))

	// Paged help has not failed to return; it is waiting in less. Judge its
	// content by the piped run, which no pager touches.
	if p.TimedOut && isPaging(p) {
		if piped := s.Get("helpPipe"); piped.OK() {
			t := strings.TrimSpace(visibleText(piped.Raw))
			if len(t) > 20 {
				return pass("C-HELP-EXISTS", Clarity, "Help is available",
					fmt.Sprintf("%s printed %d lines, through a pager on a terminal. Paging itself is reported as V-PAGER.",
						m.HelpFlag, len(strings.Split(t, "\n"))))
			}
		}
	}

	if p.TimedOut {
		return fail("C-HELP-EXISTS", Clarity, m.HelpFlag+" does not return", Critical,
			fmt.Sprintf("Running %s did not terminate. Help is the one thing a user reaches for when stuck, and it is the first thing a screen reader user runs on an unfamiliar tool.", m.HelpFlag),
			nil, "Make the help flag short-circuit everything else and exit immediately.")
	}
	if len(text) < 20 {
		ev := []string{fmt.Sprintf("exit code %d", p.Code)}
		if text == "" {
			ev = append(ev, "no output at all")
		} else {
			ev = append(ev, "output: "+excerpt(text, 72))
		}
		return fail("C-HELP-EXISTS", Clarity, m.HelpFlag+" produces no help", Critical,
			fmt.Sprintf("Running %s produced %d characters of output. There is no way to discover what the tool does without leaving the terminal.", m.HelpFlag, len(text)),
			ev, "Print a usage summary, the available options and at least one example.")
	}
	return pass("C-HELP-EXISTS", Clarity, "Help is available",
		fmt.Sprintf("%s printed %d lines.", m.HelpFlag, len(strings.Split(text, "\n"))))
}

func checkHelpExit(s *probe.Set) []Finding {
	p := s.Get("helpPipe")
	if !p.OK() || p.TimedOut {
		return nil
	}
	if p.Code == 0 {
		return []Finding{pass("C-HELP-EXIT", Clarity, "Help exits successfully", s.Meta.HelpFlag+" exited 0.")}
	}
	return []Finding{fail("C-HELP-EXIT", Clarity, "Help exits with an error code", Minor,
		fmt.Sprintf("%s exited %d. Asking for help is not a failure, and a non-zero code here breaks shell chains and makes wrappers report a problem that did not happen.", s.Meta.HelpFlag, p.Code),
		nil, "Exit 0 when help was explicitly requested. Reserve non-zero for help printed because the invocation was wrong.")}
}

func checkHelpStream(s *probe.Set) []Finding {
	p := s.Get("helpPipe")
	if !p.OK() || p.TimedOut {
		return nil
	}
	out := strings.TrimSpace(visibleText(p.Stdout))
	errText := strings.TrimSpace(visibleText(p.Stderr))
	if len(out) > 20 {
		return []Finding{pass("C-HELP-STREAM", Clarity, "Help goes to stdout",
			"Help can be piped, paged and saved.")}
	}
	if len(errText) > 20 {
		return []Finding{fail("C-HELP-STREAM", Clarity, "Help printed to stderr", Moderate,
			fmt.Sprintf("%s writes to stderr, so \"cmd --help | less\" and \"cmd --help > notes.txt\" both come back empty. Paging is how someone reading by speech gets through a long help text at their own pace.", s.Meta.HelpFlag),
			[]string{fmt.Sprintf("stdout: %d chars, stderr: %d chars", len(out), len(errText))},
			"Requested help goes to stdout. Only help printed in response to a usage error belongs on stderr.")}
	}
	return nil
}

func checkErrorExit(s *probe.Set) []Finding {
	p := s.Get("badFlag")
	if !p.OK() || p.TimedOut {
		return nil
	}
	if p.Code != 0 {
		return []Finding{pass("C-ERROR-EXIT", Clarity, "Bad input fails loudly",
			fmt.Sprintf("An unrecognised flag exited %d.", p.Code))}
	}
	return []Finding{fail("C-ERROR-EXIT", Clarity, "Bad input exits successfully", Serious,
		fmt.Sprintf("Passing %s exited 0. A typo is silently accepted, so the only signal that something went wrong is whatever the user can spot in the output — which is no signal at all if they cannot see it, or are reading it one line at a time.", s.Meta.BadFlag),
		nil, "Reject unknown options with a non-zero exit code.")}
}

func checkErrorStream(s *probe.Set) []Finding {
	p := s.Get("badFlag")
	if !p.OK() || p.TimedOut {
		return nil
	}
	errText := strings.TrimSpace(visibleText(p.Stderr))
	out := strings.TrimSpace(visibleText(p.Stdout))
	if errText != "" {
		return []Finding{pass("C-ERROR-STREAM", Clarity, "Errors go to stderr",
			"The error is visible even when stdout is redirected.")}
	}
	if out != "" {
		return []Finding{fail("C-ERROR-STREAM", Clarity, "Errors printed to stdout", Moderate,
			"The error message went to stdout. Redirect the output to a file — which is exactly what someone does before reading it in an editor with a screen reader — and the error vanishes into the file instead of reaching the terminal.",
			[]string{"stdout: " + excerpt(out, 60)},
			"Diagnostics go to stderr; only the tool's actual product goes to stdout.")}
	}
	return []Finding{fail("C-ERROR-STREAM", Clarity, "Bad input produces no message", Serious,
		"An unrecognised flag produced no output on either stream. The user gets nothing to act on.",
		nil, "Always say what was rejected and why.")}
}

func checkErrorActionable(s *probe.Set) []Finding {
	p := s.Get("badFlag")
	if !p.OK() || p.TimedOut {
		return nil
	}
	text := strings.TrimSpace(visibleText(p.Raw))
	if text == "" {
		return nil
	}
	m := s.Meta
	lines := strings.Split(text, "\n")
	namesInput := strings.Contains(text, m.BadFlag) || strings.Contains(text, strings.TrimPrefix(m.BadFlag, "--"))
	pointsOn := pointsOnRe.MatchString(text)

	var missing []string
	if !namesInput {
		missing = append(missing, "it does not repeat back the input it rejected")
	}
	if !pointsOn {
		missing = append(missing, "it does not say where to look next")
	}
	if len(lines) > 40 {
		missing = append(missing, fmt.Sprintf("it dumps %d lines of help on top of the message", len(lines)))
	}

	first := ""
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			first = l
			break
		}
	}
	if len(missing) == 0 {
		return []Finding{pass("C-ERROR-ACTIONABLE", Clarity, "Errors are actionable",
			"The message names the rejected input and points the user somewhere.", excerpt(first, 70))}
	}
	sev := Minor
	if len(missing) > 1 {
		sev = Moderate
	}
	return []Finding{fail("C-ERROR-ACTIONABLE", Clarity, "Error message is not actionable", sev,
		fmt.Sprintf("The message for an unrecognised flag is incomplete: %s. Read aloud, an error that does not name the offending input and does not say what to do next leaves nothing to act on.", strings.Join(missing, "; ")),
		[]string{"first line: " + excerpt(first, 70)},
		"Quote the input you rejected, suggest the nearest valid option, and name the one command that lists them all.")}
}

func checkHelpStructure(s *probe.Set) []Finding {
	help := helpText(s)
	if help == "" {
		return nil
	}
	hasSynopsis := synopsis(help)
	found := headings(help)

	var missing []string
	if !hasSynopsis {
		missing = append(missing, "no usage line")
	}
	if len(found) == 0 {
		missing = append(missing, "no headings to navigate by")
	}

	if len(missing) == 0 {
		return []Finding{pass("C-HELP-STRUCTURE", Clarity, "Help can be navigated",
			fmt.Sprintf("A usage line, and %d %s: %s.", len(found), plural(len(found), "heading", "headings"),
				strings.Join(trim(found, 3), ", ")))}
	}

	// Losing one landmark is awkward; losing both leaves nothing to aim at.
	sev := Minor
	if len(missing) == 2 {
		sev = Moderate
	}
	var ev []string
	if len(found) > 0 {
		ev = append(ev, "headings found: "+strings.Join(trim(found, 3), ", "))
	}
	return []Finding{fail("C-HELP-STRUCTURE", Clarity, "Help is hard to navigate", sev,
		fmt.Sprintf("%s. Reading by speech is linear: without a landmark to search for, reaching the part you want means hearing everything before it.", strings.Join(missing, ", ")),
		ev,
		"Give the help a usage line and group the rest under short headings with their contents indented beneath.")}
}

// synopsis reports whether the help opens with something a reader can
// recognise as the invocation. The word "usage" is the usual marker, but it is
// English, so a line near the top carrying bracketed or angled placeholders
// counts too — that shape is what a synopsis looks like in any language.
func synopsis(help string) bool {
	if usageRe.MatchString(help) {
		return true
	}
	lines := strings.Split(help, "\n")
	for i, l := range lines {
		if i >= 15 {
			break
		}
		if placeholderRe.MatchString(l) {
			return true
		}
	}
	return false
}

// headings finds the lines a reader could search for to skip ahead.
//
// Structure, not spelling. A heading sits at the outermost indentation of the
// help and has more-indented content under it, which is true of "Options:" and
// equally of git's "start a working area" — and false of a bare wall of flags,
// which the old spelling-based rule passed because a line beginning with a dash
// counted as a section in its own right.
func headings(help string) []string {
	lines := strings.Split(help, "\n")
	indents := make([]int, len(lines))
	outer := -1
	for i, l := range lines {
		if strings.TrimSpace(l) == "" {
			indents[i] = -1
			continue
		}
		indents[i] = len(l) - len(strings.TrimLeft(l, " \t"))
		if outer < 0 || indents[i] < outer {
			outer = indents[i]
		}
	}
	if outer < 0 {
		return nil
	}

	var out []string
	for i, l := range lines {
		if indents[i] != outer {
			continue
		}
		text := strings.TrimSpace(l)
		// A flag is an entry, not a heading for entries; and a heading is a
		// label, so a line long enough to be prose is not one.
		if strings.HasPrefix(text, "-") || len(text) > 60 {
			continue
		}
		if usageRe.MatchString(text) || placeholderRe.MatchString(text) {
			continue // the synopsis, counted separately
		}
		// Content beneath, allowing one blank line between.
		for j := i + 1; j < len(lines) && j <= i+2; j++ {
			if indents[j] == -1 {
				continue
			}
			if indents[j] > outer {
				out = append(out, text)
			}
			break
		}
	}
	return out
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
