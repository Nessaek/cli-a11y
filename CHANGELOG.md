# Changelog

Each released version has a section here. The release workflow reads it: the
text under a version's heading becomes the body of that version's release page,
so write it for someone deciding whether to upgrade. Everything that does not
change between releases — the install line, the requirements, the caveats —
lives in `.github/release-footer.md` and is appended automatically.

Add to `Unreleased` as you go, then rename that heading when you tag.

## Unreleased

**It can audit an interactive flow now.** Everything before this watched a
program run; with `--script` the tool holds the conversation — waiting for each
prompt and typing the answer the script gives — and grades the exchange itself.
Six new rules cover what only exists between a question and its answer: typed
answers that never appear on screen, a prompt repainted on every keystroke, a
cursor hidden while input is wanted, prompts that don't say what Return will do,
and a dialogue that works on a capable terminal but breaks on a plain one.

Nothing is typed into a program without a script. Inferring an answer from the
prompt would mean a wrong guess typed into something running for real, and a
script is also the only way to tell what was measured afterwards.

An `expect` that never matches stops the dialogue and is reported, but is not
scored against the target: a prompt that never came and a prompt worded
differently are the same observation from outside, and the script is the likelier
culprit.

**The rules were checked against a real screen reader, and three were wrong.**
A session driving macOS VoiceOver over its AppleScript bridge, written up in
`docs/screen-reader-session.md`, found that box-drawing and braille characters
are silent rather than announced cell by cell; that a repainted line is diffed
rather than re-read, so a counter arrives as bare digits with its label said
once; and that the ASCII fallback the tool recommended is the worst option
available — a 100-column rule of `=` takes 45 seconds to speak against 0.76s
for the box-drawing one. Those three rules now state what was measured.

**New check `V-SPOKEN-RULE`** for dividers built from `=` or `+`, the only two
characters in common use for rules that a synthesiser pronounces. Everything
else tested — `-` `_` `*` `#` `.` `/` `\` `:` `|` `^` `~` and the box-drawing
set — is silent.

**`C-HELP-STRUCTURE` was inverted.** It took any line beginning with a dash as
proof of an options section, so a help with no headings at all passed while
git, whose headings are in its own words, failed. Headings are now found by
shape: a short line at the outermost indentation with indented content beneath.
That works in any language. git goes from 88 to 92.

**Five checks are gone.** `C-READABILITY` bundled three arbitrary thresholds,
and its line-length half duplicated `V-WIDTH` and `V-REFLOW` while measuring it
worse; sentence statistics are meaningless on flag descriptions anyway.
`C-VERSION`, `C-HELP-EXAMPLES` and `M-MACHINE-OUTPUT` were real advice about
CLI design that applies to every user equally, so none of them named an access
barrier. `D-STEP` fired on essentially every multi-prompt tool, and numbering
your prompts is not a change maintainers make.

**A dimension where nothing could be judged no longer reports a score.** It said
"0 of 6 checks failed, score 100/100" when all six were not-checked — the same
claim as a pass for a probe that never ran. It now says so plainly, and the JSON
omits `score` and carries `judged` and `skipped` instead.

## v0.2.0 — 2026-12-20

**The report is now held to the rules it enforces.** Its severity labels were
coloured text, which is at the mercy of the terminal's background — ANSI yellow
reads 15:1 on a dark terminal and 1.1:1 on a light one. They are now badges that
set a foreground and a background together, fixing the contrast whatever theme
the reader has: white on red at 5.8:1, black on yellow at 12.3:1. Tests parse
the real coloured output and assert that nothing is faint, that no colour is set
without a background, that every pair clears WCAG AA, and that colour only ever
wraps a word which already says the same thing.

**Line wrapping measured bytes rather than columns**, counting escape sequences
toward the width, so turning colour on silently changed the layout. Found by
writing the test above.

## v0.1.0 — 2026-12-20

First release. Runs a command-line tool under a range of terminal conditions — a
real pty, a pipe, `NO_COLOR`, `TERM=dumb`, 40 columns and 100 — and grades how
usable the result is for someone on a screen reader, a magnifier, a
high-contrast theme, voice control or switch access.

23 checks across three dimensions: vision and screen readers (contrast, colour
as the only signal, `NO_COLOR`, in-place redrawing, glyphs with no ASCII
fallback, reflow), interaction (prompts with no way to answer up front,
arrow-key menus, countdowns), and comprehension (help, exit codes, stream
discipline, actionable errors). Findings carry a severity and a fix; `--json`
and a non-zero exit make it usable in CI.
