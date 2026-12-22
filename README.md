# cli-a11y

Runs a CLI under a range of terminal conditions and grades how usable the result
is for someone on a screen reader, a magnifier, a high-contrast theme, voice
control or switch access.

```bash
cli-a11y -- git status
```

Findings by severity, non-zero exit when something serious turns up, `--json`
for CI.

## Install

Go 1.24+. One dependency, [`creack/pty`](https://github.com/creack/pty).

```bash
go install github.com/Nessaek/cli-a11y/cmd/cli-a11y@latest
```

Prebuilt macOS and Linux binaries are on the
[latest release](https://github.com/Nessaek/cli-a11y/releases/latest). From a
checkout, `go build -o cli-a11y ./cmd/cli-a11y`.

## Use

`--help` and `--version` alone are a shallow audit. Progress bars, prompts and
status colours live in the real work, so point it at some:

```bash
cli-a11y --cmd "status" --cmd "log --oneline -5" -- git
```

Each `--cmd` runs the tool for real. Don't point it at anything destructive.

| | |
|---|---|
| `--cmd "<args>"` | Extra invocation to exercise. Repeatable. |
| `--script <file>` | Answer an interactive flow. See below. |
| `--fail-on <level>` | `critical`, `serious` (default), `moderate`, `minor`, `none`. |
| `--json` | Full report as JSON. |
| `--quiet` | Failures only. |
| `--timeout <duration>` | Per-probe timeout, e.g. `10s`. |
| `--dir <path>` | Working directory for the target. |

Exit codes: `0` clean at your threshold, `1` findings, `2` couldn't run the
target.

## Interactive flows

Some faults only exist between a question and its answer. Give the tool a
script and it answers the prompts:

```
# init.txt
expect Project name
send   demo
expect Use TypeScript?
key    Down
key    Enter
expect Create it?
send   yes
```

```bash
cli-a11y --script init.txt -- ./my-tool init
```

`expect` waits for text, `send` types a line, `type` types without Return, and
`key` presses one of enter, tab, space, up, down, left, right, escape,
backspace, home, end, ctrl-c, ctrl-d. Matching ignores case and reads what is
on screen after escapes and overwrites are applied, so a redrawing prompt still
matches. `#` starts a comment.

Nothing is typed without a script. Reading the prompt and guessing would mean a
wrong guess typed into something running for real.

Don't put real secrets in a script. Password, passphrase, token and key prompts
are recognised by wording and exempted from the check on showing what was
typed, so there is no need to.

The script runs on a normal terminal, under `NO_COLOR`, under `TERM=dumb` and
at 40 columns. An `expect` that never matches stops the dialogue and is
reported, but not scored against the target: from outside, a prompt that never
came and a prompt worded differently look the same.

Worked example against a real CLI:
[examples/npm-init.script](examples/npm-init.script).

## What it checks

Each invocation is recorded as a family of runs — terminal, pipe, `NO_COLOR=1`,
`TERM=dumb`, 40 columns, 100 columns — and every check reads those recordings,
so the rule set can grow without the audit getting slower. Most rules are
comparisons: "honours `NO_COLOR`" means nothing except against the same command
without it. Piping alone would tell you very little, since most tools drop
colour, spinners and prompts as soon as stdout stops being a terminal, so
everything runs on a real pty.

**Vision and screen readers.** Colour written to a pipe. `NO_COLOR` or
`TERM=dumb` ignored. Contrast below WCAG AA. Faint text used for content.
Colour as the only signal. In-place redrawing, as repaints per second. A
terminal left with the cursor hidden or the alternate screen stuck.
Box-drawing and braille glyphs with no plainer alternative. Dividers drawn with
`=` or `+`, which a synthesiser reads one word per character. Output forced
through a pager. Overflow at 40 columns, or terminal width ignored entirely.

**Interaction and input.** Prompting with no documented way to answer up front.
Prompting when stdin is not a terminal. Arrow-key menus, which announce nothing
as the highlight moves. Prompts on a countdown.

**Comprehension.** Help that is missing, goes to stderr, or exits non-zero. Bad
input that exits 0. Errors on the wrong stream, or naming neither the input
they rejected nor where to look next. Help with no usage line or options
section.

**Interactive dialogue**, with `--script` only. Typed answers that never appear
on screen at a prompt not asking for a secret. A prompt repainted on every
keystroke, which a screen reader reads again each time. A cursor hidden while
input is wanted. Prompts that don't say what Return alone does. A dialogue that
works on a capable terminal and breaks on a plain one.

## Prior art

[gh](https://github.blog/engineering/user-experience/building-a-more-accessible-github-cli/)
and
[gcloud](https://docs.cloud.google.com/sdk/docs/enabling-accessibility-features)
both ship opt-in accessibility modes, built by hand, neither with a checker.
[termlens](https://github.com/vyncint/termlens),
[tui-test](https://github.com/microsoft/tui-test) and
[ratatui-testlib](https://github.com/raibid-labs/ratatui-testlib) are pty test
harnesses with better terminal emulation than this and no accessibility rules.

## Checked against a real screen reader

The rules were written by reading escape sequences and reasoning about what a
screen reader would do. A session driving macOS VoiceOver over its AppleScript
bridge found three of them wrong:
[docs/screen-reader-session.md](docs/screen-reader-session.md).

Box-drawing characters are silent, not announced cell by cell. Braille spinner
frames are silent too. A repainted line is diffed rather than read again, so a
counter arrives as bare digits with the word they belong to said once. And the
ASCII fallback the tool used to recommend is the worst option of all: a
100-column rule of `=` takes 45 seconds to speak, against 0.76s for the
box-drawing one it was meant to replace.

Those rules now state what was measured, and `V-SPOKEN-RULE` exists because of
it. The session covers one screen reader on one platform; that limit is stated
in the write-up rather than smoothed over.

## Limits

A clean report is not a claim of accessibility. These are the mechanically
checkable faults, and those are a minority of the ones that matter. It finds
the floor.

- It infers from escape sequences. VoiceOver's behaviour has been measured
  (above); NVDA, JAWS and Orca have not, and they differ — NVDA most of all,
  being the most used.
- Contrast is estimated against a typical dark and a typical light terminal,
  since the real background is unknowable. Failing both is solid; failing one
  is a claim about a theme, and scores lower.
- Colour-only and prompt detection are heuristics. Hostnames and status words
  don't always sort cleanly.
- A script covers one path. Branches it never reaches are never graded, and
  what a wrong answer or a validation error does is outside what is measured.
- Comprehension checks are proxies. An `Options:` heading is not
  comprehension.
- Not a VT emulator. Cursor addressing, scroll regions and soft wrapping are
  counted rather than simulated, so a full-screen TUI is measured poorly.
- Without a pty, terminal probes report as not-checked rather than passed.

## Tests

`go test ./...` pins every rule against two fixtures, one committing each fault
and one avoiding it. A rule has to fire on one and clear on the other. The
suite also audits `cli-a11y` itself, and parses its own coloured output to
check nothing is faint, that colour always comes as a foreground and background
pair clearing AA, and that colour only ever wraps a word that already says the
same thing. CI runs it under the race detector on Linux and macOS, both, since
a closed pty reads as EOF on one and EIO on the other.

Real tools are how the rules get fixed, and worth running before trusting any
number here. `git` scores 85, mostly for ignoring terminal width. `gcloud`
scores 90 and earned six false-positive fixes across two implementations: a
paged help read as a hang, a pager's bold counted as colour, `--quiet` not
recognised, a killed pager blamed for a dirty terminal, "run: gcloud help" not
counted as a next step, and alternate-screen accounting that inverted once a
real pty let the pager tidy up on exit. All six are pinned by tests.

Grading the same binary with its accessibility mode on clears exactly one
finding — 679 box-drawing characters become zero, 82 to 86 — and moves nothing
else:

```bash
CLOUDSDK_ACCESSIBILITY_SCREEN_READER=1 cli-a11y --cmd "components list" -- gcloud
```

## Releasing

Rename `## Unreleased` in `CHANGELOG.md` to the version and date, then tag. The
workflow runs the test matrix, cross-compiles for macOS and Linux on both
architectures, checks the binary reports its tag, and publishes with checksums.
It refuses a version the changelog says nothing about.

```bash
git tag -a v1.2.3 -m v1.2.3 && git push origin v1.2.3
```

A hyphenated tag (`v1.2.3-rc1`) publishes as a pre-release and does not become
`@latest`.

To see what a release would do without making one, run the workflow by hand
from the Actions tab. It builds everything and prints the notes to the job
summary, publishing nothing.

```bash
scripts/release-notes.sh v1.2.3
```
