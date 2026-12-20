// Package script parses a dialogue script: what to wait for and what to type.
//
// The tool types into a program that is running for real, so what it types is
// never inferred. A script says it explicitly, in a format meant to be read in
// a review:
//
//	# set up a new project
//	expect Project name:
//	send   demo
//	expect Use TypeScript?
//	key    Down
//	key    Enter
//
// Scripts hold keystrokes, not credentials. A password prompt is recognised
// from its own wording and exempted from the echo rule, so there is never a
// reason to put a real secret in one of these files.
package script

import (
	"fmt"
	"strings"
)

// Kind is what a step does.
type Kind int

const (
	// Expect waits until the program's visible output contains some text.
	Expect Kind = iota
	// Send types text and presses Return.
	Send
	// Type types text without pressing Return.
	Type
	// Key presses one named key.
	Key
)

func (k Kind) String() string {
	switch k {
	case Send:
		return "send"
	case Type:
		return "type"
	case Key:
		return "key"
	default:
		return "expect"
	}
}

// Step is one instruction.
type Step struct {
	Kind Kind
	// Text is the text to wait for, or to type. For Key it is the key name.
	Text string
	// Line is where this step came from, for error messages.
	Line int
}

// Keys that a step can name. Arrow keys matter most: menus that can only be
// driven with them are a barrier on their own, and pressing one is the only way
// to see what a menu does to the screen.
var keys = map[string]string{
	"enter":     "\r",
	"return":    "\r",
	"tab":       "\t",
	"space":     " ",
	"up":        "\x1b[A",
	"down":      "\x1b[B",
	"right":     "\x1b[C",
	"left":      "\x1b[D",
	"escape":    "\x1b",
	"esc":       "\x1b",
	"backspace": "\x7f",
	"home":      "\x1b[H",
	"end":       "\x1b[F",
	"ctrl-c":    "\x03",
	"ctrl-d":    "\x04",
}

// KeyBytes returns what a named key sends, and whether the name is known.
func KeyBytes(name string) (string, bool) {
	b, ok := keys[strings.ToLower(strings.TrimSpace(name))]
	return b, ok
}

// KeyNames lists every key a script may name, for an error message.
func KeyNames() []string {
	seen := map[string]bool{}
	var out []string
	for _, n := range []string{
		"enter", "return", "tab", "space", "up", "down", "left", "right",
		"escape", "esc", "backspace", "home", "end", "ctrl-c", "ctrl-d",
	} {
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}

// Bytes is what a step puts on the terminal, and whether it types anything.
func (s Step) Bytes() (string, bool) {
	switch s.Kind {
	case Send:
		return s.Text + "\r", true
	case Type:
		return s.Text, true
	case Key:
		b, ok := KeyBytes(s.Text)
		return b, ok
	default:
		return "", false
	}
}

// Parse reads a script. Blank lines and lines starting with # are ignored.
func Parse(src string) ([]Step, error) {
	var steps []Step
	for i, raw := range strings.Split(src, "\n") {
		lineNo := i + 1
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		verb, rest, _ := strings.Cut(line, " ")
		rest = strings.TrimSpace(rest)
		switch strings.ToLower(verb) {
		case "expect":
			if rest == "" {
				return nil, fmt.Errorf("line %d: expect needs some text to wait for", lineNo)
			}
			steps = append(steps, Step{Expect, rest, lineNo})
		case "send":
			// "send" with nothing after it is a bare Return, which is how a
			// script accepts a default.
			steps = append(steps, Step{Send, rest, lineNo})
		case "type":
			if rest == "" {
				return nil, fmt.Errorf("line %d: type needs some text", lineNo)
			}
			steps = append(steps, Step{Type, rest, lineNo})
		case "key":
			if _, ok := KeyBytes(rest); !ok {
				return nil, fmt.Errorf("line %d: %q is not a key name (try %s)",
					lineNo, rest, strings.Join(KeyNames(), ", "))
			}
			steps = append(steps, Step{Key, rest, lineNo})
		default:
			return nil, fmt.Errorf("line %d: %q is not expect, send, type or key", lineNo, verb)
		}
	}
	if len(steps) == 0 {
		return nil, fmt.Errorf("the script has no steps")
	}
	return steps, nil
}
