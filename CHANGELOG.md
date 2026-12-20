# Changelog

Each released version has a section here. The release workflow reads it: the
text under a version's heading becomes the body of that version's release page,
so write it for someone deciding whether to upgrade. Everything that does not
change between releases — the install line, the requirements, the caveats —
lives in `.github/release-footer.md` and is appended automatically.

Add to `Unreleased` as you go, then rename that heading when you tag.

## Unreleased

Nothing yet.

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
