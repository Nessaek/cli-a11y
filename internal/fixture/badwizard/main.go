// Command badwizard is an interactive flow that is deliberately hard to
// answer. It exists so the dialogue rules have something that fails them.
//
// Three separate faults, one per prompt: typing that never appears, a prompt
// repainted on every keystroke, and a hidden cursor. None of the prompts says
// what pressing Return alone would do, and nothing says how many there are.
// It also refuses to run on a terminal that cannot do cursor control, which is
// how a flow becomes unreachable from an Emacs shell buffer.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// stty drives the terminal through the tool of the same name. A fixture is the
// one place where shelling out beats a termios binding: it has to run on macOS
// and Linux and it is never installed anywhere.
func stty(args ...string) {
	c := exec.Command("stty", args...)
	c.Stdin = os.Stdin
	_ = c.Run()
}

func saved() string {
	c := exec.Command("stty", "-g")
	c.Stdin = os.Stdin
	out, err := c.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// readRaw collects bytes until Return, calling onKey after each one. The second
// return is false at end of input.
func readRaw(onKey func(sofar string)) (string, bool) {
	var b [1]byte
	var sofar []byte
	for {
		n, err := os.Stdin.Read(b[:])
		if n == 0 || err != nil {
			return string(sofar), false
		}
		switch b[0] {
		case '\r', '\n':
			return string(sofar), true
		case 0x04: // end of input
			return string(sofar), false
		case 0x7f:
			if len(sofar) > 0 {
				sofar = sofar[:len(sofar)-1]
			}
		default:
			sofar = append(sofar, b[0])
		}
		if onKey != nil {
			onKey(string(sofar))
		}
	}
}

// give up ends the flow when there is no more input, instead of asking the next
// question of a stream that has finished.
func giveUp(restore string) {
	if restore != "" {
		stty(restore)
	} else {
		stty("sane")
	}
	fmt.Print("\x1b[?25h\r\n")
	fmt.Fprintln(os.Stderr, "error: no input")
	os.Exit(1)
}

func main() {
	// The refusal a TUI prompt library tends to produce when it cannot drive
	// the terminal: no fallback, just a door closed.
	if os.Getenv("TERM") == "dumb" || os.Getenv("TERM") == "" {
		fmt.Fprintln(os.Stderr, "error: this terminal is not supported")
		os.Exit(1)
	}

	restore := saved()
	defer func() {
		if restore != "" {
			stty(restore)
		} else {
			stty("sane")
		}
	}()

	// One: nothing the user types is ever drawn, and it is not a password.
	stty("raw", "-echo")
	fmt.Print("Project name: ")
	name, ok := readRaw(nil)
	if !ok {
		giveUp(restore)
	}
	fmt.Print("\r\n")

	// Two: the whole prompt is repainted for every single keystroke.
	fmt.Print("Continue? ")
	answer, ok := readRaw(func(sofar string) {
		fmt.Printf("\r\x1b[2KContinue? %s", sofar)
	})
	if !ok {
		giveUp(restore)
	}
	fmt.Print("\r\n")

	// Three: the cursor is hidden while input is wanted, so there is nothing
	// on screen marking where typing goes.
	fmt.Print("\x1b[?25lConfirm: ")
	confirm, ok := readRaw(nil)
	if !ok {
		giveUp(restore)
	}
	fmt.Print("\x1b[?25h\r\n")

	if restore != "" {
		stty(restore)
	} else {
		stty("sane")
	}
	fmt.Printf("name=%s continue=%s confirm=%s\n", name, answer, confirm)
}
