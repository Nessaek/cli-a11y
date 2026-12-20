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
Seven new rules cover what only exists between a question and its answer: typed
answers that never appear on screen, a prompt repainted on every keystroke, a
cursor hidden while input is wanted, prompts that don't say what Return will do,
a multi-step flow with no sense of progress, and a dialogue that works on a
capable terminal but breaks on a plain one.

Nothing is typed into a program without a script. Inferring an answer from the
prompt would mean a wrong guess typed into something running for real, and a
script is also the only way to tell what was measured afterwards.

An `expect` that never matches stops the dialogue and is reported, but is not
scored against the target: a prompt that never came and a prompt worded
differently are the same observation from outside, and the script is the likelier
culprit.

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
