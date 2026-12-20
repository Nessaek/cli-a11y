// Command goodwizard is the same flow done well, so the dialogue rules have
// something that passes them.
//
// Every prompt says which step it is and what Return alone will do, the
// terminal does the echoing, and the cursor stays where the typing goes.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const steps = 3

// One reader for the whole flow: a fresh one per question would drop whatever
// it had buffered, and re-read input that was already answered.
var in = bufio.NewReader(os.Stdin)

func ask(n int, question, def string) string {
	fmt.Printf("Step %d of %d — %s [%s]: ", n, steps, question, def)
	line, err := in.ReadString('\n')
	if err != nil && line == "" {
		// End of input is an answer too: stop, rather than asking the next
		// question into a stream that has already finished.
		fmt.Println()
		fmt.Fprintln(os.Stderr, "no input: run with --yes to accept the defaults")
		os.Exit(1)
	}
	answer := strings.TrimSpace(line)
	if answer == "" {
		answer = def
	}
	// Saying the answer back means it is in the reading order even where the
	// echo was not, and it is the only record once the line scrolls away.
	fmt.Printf("  %s: %s\n", question, answer)
	return answer
}

func main() {
	name := ask(1, "Project name", "demo")
	ts := ask(2, "Use TypeScript?", "yes")
	confirm := ask(3, "Create it?", "no")
	fmt.Printf("name=%s typescript=%s create=%s\n", name, ts, confirm)
}
