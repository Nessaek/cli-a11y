# cli-a11y

Runs a command-line tool under a range of terminal conditions and grades how usable the result is for someone on a screen reader, a magnifier, a high-contrast theme, voice control or switch access.

```bash
cli-a11y -- git status
```

It reports findings by severity, exits non-zero when anything serious turns up, and takes `--json` for CI.

## Why

The failures are not exotic — a red `FAILED` with no word attached, a spinner that a screen reader re-announces forty times a second, faint grey hints at 3:1 contrast, a prompt with no `--yes`. Every one of those is mechanically detectable.

People have done this work, but by hand. [GitHub rebuilt the `gh` prompts](https://github.blog/engineering/user-experience/building-a-more-accessible-github-cli/) on an accessible prompting library, swapped spinners for static progress text and moved to a customisable 4-bit palette, all behind `gh a11y`; `gcloud` ships an [`accessibility/screen_reader` property](https://docs.cloud.google.com/sdk/docs/enabling-accessibility-features) that flattens unicode tables and replaces spinners. Both are opt-in modes, and neither came with a checker. Search for "CLI accessibility tool" and you get web auditors that happen to run in a terminal — pa11y, axe-core — which is the inverse of this.

What does exist is a family of PTY test harnesses: [termlens](https://github.com/vyncint/termlens), [microsoft/tui-test](https://github.com/microsoft/tui-test), [ratatui-testlib](https://github.com/raibid-labs/ratatui-testlib). They spawn a binary on a real pty and render its output through a VT emulator so you can assert on the screen a user would see. None of them carries accessibility rules — they are the layer underneath this, and a more rigorous one than the terminal emulation here. See [What it can't do](#what-it-cant-do).

The thing that decided the design was realising that piping a CLI's output tells you almost nothing. Most tools suppress colour, spinners and prompts the moment stdout stops being a terminal, so a pipe-based checker grades output that no terminal user ever sees. The faults live on the terminal path specifically, which means the checker has to run the tool on a real pty.

## Running it

Go 1.24+. One dependency, [`creack/pty`](https://github.com/creack/pty).

```bash
go install github.com/Nessaek/cli-a11y/cmd/cli-a11y@latest
```

Or take a binary for macOS or Linux, Intel or ARM, from the
[latest release](https://github.com/Nessaek/cli-a11y/releases/latest).

Or from a checkout:

```bash
go build -o cli-a11y ./cmd/cli-a11y
```

```bash
./cli-a11y -- your-tool
```

`--help` and `--version` alone are a shallow audit. Progress bars, prompts and status colours live in the real work, so point it at some:

```bash
cli-a11y --cmd "status" --cmd "log --oneline -5" -- git
```

Each `--cmd` runs the tool for real. Don't point it at anything destructive.

Useful flags:

| | |
|---|---|
| `--cmd "<args>"` | Extra invocation to exercise. Repeatable. |
| `--fail-on <level>` | `critical`, `serious` (default), `moderate`, `minor`, `none`. |
| `--json` | Full report as JSON. |
| `--quiet` | Failures only, without the roll-call of what passed. |
| `--timeout <duration>` | Per-probe timeout, e.g. `10s`. |
| `--dir <path>` | Working directory for the target. |

Exit codes: `0` clean at your threshold, `1` findings, `2` couldn't run the target.

## Auditing an interactive flow

Everything above watches a program run. A wizard, a confirmation or any other
prompt has faults that only exist between a question and its answer, and
reaching those means answering it. Give the tool a script and it holds the
conversation:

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

A worked example that runs against a real CLI is in
[examples/npm-init.script](examples/npm-init.script).

`expect` waits for text to appear, `send` types a line, `type` types without
Return, and `key` presses one of enter, tab, space, up, down, left, right,
escape, backspace, home, end, ctrl-c or ctrl-d. Matching is on what a reader
would see — escapes stripped, overwrites applied — and ignores case, so a
redrawing prompt still matches. Comments start with `#`.

Nothing is ever typed into a program without a script. The alternative, reading
the prompt and guessing an answer, means a wrong guess typed into something that
is running for real.

Scripts hold keystrokes, not credentials. A prompt that asks for a password,
passphrase, token or key is recognised from its own wording and exempted from
the rule about showing what was typed, so there is no reason to put a real
secret in one of these files.

The script runs on a normal terminal, with `NO_COLOR`, with `TERM=dumb` and at
40 columns, which is how a flow that only works on a capable terminal gets
caught.

If an `expect` never matches, the dialogue stops there and nothing further is
typed. That is reported, but it is **not** scored against the target: from
outside, a prompt that never came and a prompt worded differently look
identical, and guessing which would mean blaming a program for the script's
mistake.

## How it works

Every check reads from a fixed set of recorded runs. Nothing spawns the target on its own, so the rule set can grow without the audit getting slower.

**The probe matrix.** Each invocation is run as a family: on a terminal, through a pipe, with `NO_COLOR=1`, under `TERM=dumb`, at 40 columns and at 100. Most of the interesting questions are comparisons — "does it honour `NO_COLOR`" means nothing except against the same command without it.

**The pty.** `pty.StartWithSize` gives the target a real terminal at a known size, and holding stdin open is simply a matter of not writing to it. This was the whole difficulty in the first version of this tool, written in Node: with no pty binding available it drove `script(1)`, which rejects the socketpair Go and Node both hand out for a pipe, rejects a FIFO for the same reason, accepts only a real shell pipe, cannot be resized from outside, and has to be torn down as a process group — destroying the exit code, which then needed a temp file to carry it back out. All of that is gone. The one thing worth keeping from it is a note in `internal/run`: the line discipline echoes the EOF we send as `^D` and rubs it out again, and that echo is not the CLI's output.

**Reading the output.** A hand-written SGR parser resolves every colour to RGB — the 16 named colours, the 256-colour cube, truecolour — and computes WCAG contrast. It resolves bold-plus-basic-colour to the bright variant, because that is what terminals actually draw, and blends faint text halfway into the background for the same reason. Carriage returns are replayed as overwrites, so a spinner measures as the eight columns the user sees rather than the nine hundred bytes it wrote.

**Scoring.** Each finding carries a severity weight off 100, per dimension and overall. It's a summary, not the point; the findings are the point.

## What it checks

**Vision and screen readers.** Colour written to a pipe. `NO_COLOR` and `TERM=dumb` ignored. Contrast below WCAG AA, measured against both a dark and a light terminal. Faint text used for content. Colour as the only signal. In-place redrawing, measured as repaints per second. A terminal left with the cursor hidden or the alternate screen stuck. Box-drawing and braille glyphs with no ASCII fallback. Output forced through a pager. Output that overflows 40 columns, or that ignores the terminal width entirely.

**Interaction and input.** Prompting with no documented way to answer up front. Prompting even when stdin is not a terminal, which nothing can drive. Arrow-key menus, which a screen reader cannot follow because nothing is announced when the highlight moves. Prompts on a countdown. No machine-readable output mode — scripting is how many disabled users avoid a difficult interface altogether.

**Comprehension.** Help that doesn't exist, goes to stderr, or exits non-zero. Bad input that exits 0. Errors on the wrong stream, or that neither name the input they rejected nor say where to look next. Help with no usage line, no options section, no examples. Long lines and long sentences.

**Interactive dialogue**, only with `--script`. Typed answers that never appear on screen, at a prompt that isn't asking for a secret. A prompt repainted on every keystroke, which a screen reader reads again each time. A cursor hidden while input is wanted, leaving nothing marking where typing goes. Prompts that don't say what Return alone will do. A multi-step flow that never says which step you are on. A dialogue that works on a capable terminal and breaks on a plain one.

## Does it actually work

`go test ./...` pins every rule to two fixtures: `internal/fixture/bad`, which commits each fault deliberately, and `internal/fixture/good`, which is the same tool built the other way round. A rule has to fire on one and clear on the other. A rule that can't tell them apart is worse than no rule, because it spends the reader's attention on nothing.

The suite also audits `cli-a11y` itself — its help, version, error handling and bare invocation — and fails if any of it comes back serious. The report it prints is held to the rules separately: tests parse the real coloured output and assert that nothing is faint, that every colour comes as a foreground and background together and clears WCAG AA, and that colour only ever wraps a word which already says the same thing.

That last rule is why the severity labels are badges rather than coloured text. A foreground colour alone is at the mercy of the terminal's background — ANSI yellow reads at 15:1 on a dark terminal and 1.1:1 on a light one — so the report set its own background too, fixing the pair and the contrast whatever theme the reader has. Writing that test immediately caught a second fault: line wrapping measured bytes rather than columns, counting escape sequences toward the width, so turning colour on silently changed the layout.

CI runs the suite under the race detector on Linux and macOS, against Go 1.24 and the current release — both platforms, because a closed pty reads as EOF on one and EIO on the other.

Pointing it at real tools is how the rules actually get fixed, and it is worth doing before trusting any number it produces. `git` scores 85: it ignores the terminal width, overflows at 40 columns, and its top-level help lists flags only inside the usage synopsis with no navigable options section. `gcloud` scores 90, the remaining findings being a spinner, narrow-terminal overflow and a pager.

`gcloud` earned most of the rule fixes here, because it does enough unusual things to expose bad rules. It produced six false positives over two implementations: a paged help counted as a hang, a pager's bold and underline counted as ignoring `NO_COLOR`, `--quiet` not recognised as a non-interactive flag, a killed pager blamed for leaving the terminal dirty, an error message saying "run: gcloud help" not counted as pointing anywhere, and — only in Go — pager detection that counted alternate-screen entries against exits. That last one inverts precisely when the pager handles its terminating signal and tidies up on the way out, which a real pty lets it do and `script(1)` did not. All six are fixed and pinned by tests.

It is also worth grading the same binary twice, with an accessibility mode off and on:

```bash
cli-a11y --cmd "components list" -- gcloud
```

```bash
CLOUDSDK_ACCESSIBILITY_SCREEN_READER=1 cli-a11y --cmd "components list" -- gcloud
```

One finding clears: `V-GLYPHS`, as 679 box-drawing characters become zero, and the score goes from 82 to 86. Nothing else moves. With accessibility mode on, `gcloud` still ignores the terminal width, still overflows at 40 columns, and still redraws in place. A documented accessibility mode is not the same as an accessible tool, and the checks can tell the difference.

## What it can't do

**It can't tell you what a screen reader says.** It reads the escape sequences and infers. A tool that repaints a line 40 times a second is a problem for NVDA, JAWS, VoiceOver and Orca in different ways and to different degrees, and the finding flattens that.

**Contrast is an estimate.** Terminals re-theme the ANSI palette freely, and the real background is unknowable, so contrast is computed against a typical dark and a typical light terminal. A colour that fails both is unarguable; one that fails a single background is a statement about a theme assumption, which is why it scores lower.

**Colour-only and prompt detection are heuristics.** A coloured run counts as self-labelling if it looks like a status token — `[ok]`, `DOWN`, a cross — and as colour-only if it looks like a value. Hostnames and status words don't always sort themselves cleanly.

**A dialogue is only as good as its script.** The tool answers the questions the script names and no others, so a branch it never reaches is a branch it never grades, and a prompt worded differently from the script stops the dialogue rather than failing it. The script also fixes one path through the flow: whatever a wrong answer or a validation error does is outside what gets measured.

**The comprehension checks are proxies.** Sentence length and the presence of an `Options:` heading are not comprehension, and a tool can score well on all of them while still being baffling.

**The terminal emulation is crude.** Output is parsed for escape sequences and carriage returns are replayed as overwrites, which is enough to measure colour, repaint churn and line width in the common case. It is not a VT emulator: cursor addressing, scroll regions and soft wrapping are counted rather than simulated, so a full-screen TUI is measured less accurately than a line-oriented tool.

**No pty means a shallow audit.** Where a pty cannot be allocated, terminal probes are reported as not-checked rather than passed.

The largest real gap is that a clean report is not a claim of accessibility. Everything here is mechanically checkable, and mechanically checkable faults are a minority of the ones that matter. It finds the floor, not the ceiling.

## Releasing

Tagging is the whole process. `.github/workflows/release.yml` runs the full
test matrix, cross-compiles for macOS and Linux on both architectures, checks
the binary reports the tag it was built from, and publishes the release with
checksums.

Write the notes first — the workflow refuses to release a version that
`CHANGELOG.md` says nothing about, because a release page nobody wrote is worse
than none. Rename `## Unreleased` to the version and date, then:

```bash
git tag -a v1.2.3 -m v1.2.3 && git push origin v1.2.3
```

A tag with a hyphen (`v1.2.3-rc1`) is published as a pre-release and does not
become `@latest`.

To see what a release would look like without making one, run the workflow by
hand from the Actions tab: it builds everything and prints the notes to the job
summary, but publishes nothing.

```bash
gh workflow run release.yml -f version=v1.2.3
```

Preview just the notes locally:

```bash
scripts/release-notes.sh v1.2.3
```
