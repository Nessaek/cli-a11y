package run

import (
	"strings"
	"sync"
	"time"

	"github.com/Nessaek/cli-a11y/internal/ansi"
	"github.com/Nessaek/cli-a11y/internal/script"
)

// DefaultStepTimeout bounds one expect. A prompt that takes longer than this to
// appear is itself worth reporting, and waiting longer only makes a stuck
// script expensive.
const DefaultStepTimeout = 5 * time.Second

// settleQuiet is how long output must stay still before a reply is considered
// finished. Terminals echo a keystroke within a millisecond or two; a prompt
// redrawing itself takes a few more.
const settleQuiet = 150 * time.Millisecond

// settleCap bounds the same wait, for a program that never stops printing.
const settleCap = 1200 * time.Millisecond

// Turn is what happened around one script step.
//
// Keeping the output per step is the whole point: "was the answer echoed" and
// "is the prompt redrawn on every keystroke" are questions about one exchange,
// and they cannot be asked of the run's output as a single blob.
type Turn struct {
	Kind string `json:"kind"`
	// Text is what was waited for, typed, or the key name.
	Text string `json:"text"`
	Line int    `json:"line"`
	// Matched says whether an expect found its text. Always true for the
	// steps that type something.
	Matched bool `json:"matched"`
	// Waited is how long the step took.
	Waited time.Duration `json:"waited_ms"`
	// Output is the raw bytes the program produced during this step, and only
	// during this step: turns never overlap, so joining the earlier ones gives
	// exactly the state of the screen when this step began. Rules about where
	// the cursor was, or what had already been said, depend on that.
	Output string `json:"-"`
}

// syncBuf is an output buffer written by the reader goroutine and read by the
// dialogue as it runs.
type syncBuf struct {
	mu  sync.Mutex
	buf []byte
}

func (b *syncBuf) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buf = append(b.buf, p...)
	return len(p), nil
}

func (b *syncBuf) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return string(b.buf)
}

func (b *syncBuf) Len() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.buf)
}

// from returns everything written after offset n.
func (b *syncBuf) from(n int) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if n >= len(b.buf) {
		return ""
	}
	return string(b.buf[n:])
}

// writer is what the dialogue types into.
type writer interface{ WriteString(string) (int, error) }

// converse walks the script, typing only once what it is waiting for appears.
//
// Matching is on visible text — escapes stripped and carriage returns replayed
// — because a prompt that redraws itself is still one prompt to the person
// reading it. Case is ignored: a script should not fail over "Continue?" versus
// "continue?".
//
// Each match consumes everything produced so far, so a script with the same
// prompt twice waits for it twice instead of matching the first one again.
func converse(w writer, out *syncBuf, steps []script.Step, stepTimeout time.Duration, done <-chan struct{}) []Turn {
	if stepTimeout <= 0 {
		stepTimeout = DefaultStepTimeout
	}
	turns := make([]Turn, 0, len(steps))
	cursor := 0

	for _, st := range steps {
		turn := Turn{Kind: st.Kind.String(), Text: st.Text, Line: st.Line, Matched: true}
		started := time.Now()
		// Where this step's own output begins. Matching still searches from
		// the consume cursor, which may be further back: an expect can be
		// satisfied by a prompt that arrived while the last reply was settling,
		// and that prompt belongs to the reply's turn, not this one.
		start := out.Len()

		if st.Kind == script.Expect {
			matched, consumed := await(out, cursor, st.Text, stepTimeout, done)
			turn.Matched = matched
			turn.Waited = time.Since(started)
			turn.Output = out.from(start)
			cursor = consumed
			turns = append(turns, turn)
			if !matched {
				// The program never asked what the script expected. Typing the
				// rest would answer questions nobody posed.
				return turns
			}
			continue
		}

		b, ok := st.Bytes()
		if !ok {
			turn.Matched = false
			turns = append(turns, turn)
			return turns
		}
		if _, err := w.WriteString(b); err != nil {
			turn.Matched = false
			turns = append(turns, turn)
			return turns
		}
		settle(out, done)
		turn.Waited = time.Since(started)
		turn.Output = out.from(start)
		// What the program printed in reply has been seen, but it is left
		// unconsumed: a prompt often arrives in the same breath as the echo,
		// and the next expect should be allowed to find it.
		turns = append(turns, turn)
	}
	return turns
}

// await waits for text to appear after offset, returning whether it did and how
// much output is now consumed.
func await(out *syncBuf, offset int, text string, limit time.Duration, done <-chan struct{}) (bool, int) {
	want := strings.ToLower(text)
	deadline := time.Now().Add(limit)
	for {
		if strings.Contains(strings.ToLower(visible(out.from(offset))), want) {
			return true, out.Len()
		}
		if time.Now().After(deadline) {
			return false, out.Len()
		}
		select {
		case <-done:
			// The program exited. One last look, because the prompt may be in
			// the output it flushed on the way out.
			if strings.Contains(strings.ToLower(visible(out.from(offset))), want) {
				return true, out.Len()
			}
			return false, out.Len()
		case <-time.After(10 * time.Millisecond):
		}
	}
}

// settle waits for output to stop changing, so a reply can be attributed to the
// keystroke that caused it.
func settle(out *syncBuf, done <-chan struct{}) {
	deadline := time.Now().Add(settleCap)
	last := out.Len()
	quietSince := time.Now()
	for time.Now().Before(deadline) {
		select {
		case <-done:
			return
		case <-time.After(10 * time.Millisecond):
		}
		if n := out.Len(); n != last {
			last = n
			quietSince = time.Now()
			continue
		}
		if time.Since(quietSince) >= settleQuiet {
			return
		}
	}
}

// visible renders output the way a reader sees it: escapes gone, overwrites
// applied. It is deliberately the same treatment the checks apply, so a script
// matches what a person would read rather than the bytes underneath.
func visible(raw string) string {
	lines := strings.Split(ansi.Strip(raw), "\n")
	for i, l := range lines {
		var buf []rune
		col := 0
		for _, ch := range l {
			if ch == '\r' {
				col = 0
				continue
			}
			if col < len(buf) {
				buf[col] = ch
			} else {
				buf = append(buf, ch)
			}
			col++
		}
		lines[i] = string(buf)
	}
	return strings.Join(lines, "\n")
}
