# What VoiceOver actually does

Every rule in this tool was written by reading escape sequences and reasoning
about what a screen reader would do with them. This is the record of checking
that reasoning against a real one. Three rules were wrong.

macOS 26, VoiceOver with the default voice, Terminal.app. VoiceOver was driven
over its AppleScript bridge, so the announcements below are its own text, not a
transcription. Speech durations come from `say -o` rendered to a file and
measured with `afinfo`, which uses the same synthesiser.

## Colour alone says nothing — confirmed

Reading a corpus line by line, the colour-only line and the labelled line
announce as:

| on screen | announced |
|---|---|
| `api` (red) | `api` |
| `FAILED api` (FAILED in red) | `FAILED api` |

Nothing carries the red. This is the one rule the session confirmed exactly as
written.

## Box-drawing is silent, not noisy — V-GLYPHS was wrong

The rule said box-drawing characters "are often announced cell by cell, turning
a table border into a paragraph of speech", and that braille spinner frames
"are read as literal braille". Measured at twenty characters each:

| characters | speech |
|---|---|
| `──────────` ×10 | 0.47s |
| `┌┬┐└┴┘├┼┤` | 0.47s |
| `⠋⠙⠹⠸⠼⠴` | 0.47s |
| `─` ×100 | 0.76s |

They are silent. The 0.47s is the floor for any non-empty file.

The cost is real but different. A box-drawn table turns two lines of data into
five. Walking the VO cursor up through one, three of the five lines announced
nothing at all — so a user arrowing through gets no signal that the cursor
moved. Silent lines to navigate past, not a paragraph of speech.

## The ASCII fallback can be far worse — the advice was wrong

The rule told tools to "offer an ASCII table or marker style". Its pass message
said ASCII is "what every terminal and screen reader handles". Both are false
for the two characters most used to draw ASCII rules:

| 20 characters of | speech | |
|---|---|---|
| `=` | 9.19s | spoken, one word each |
| `+` | 6.63s | spoken, one word each |
| `-` `_` `*` `#` `.` `/` `\` `:` | ≤0.01s | silent |
| `\|` `^` `~` | ≤0.76s | silent |

A 100-column rule of `=` takes **45.56 seconds** to read aloud. The
box-drawing equivalent takes 0.76s. The tool was recommending a change that
makes the output sixty times slower to listen to.

This is now its own rule, `V-SPOKEN-RULE`, and the glyph advice says to drop
rules rather than translate them.

## A repainted line is diffed, not re-read — V-ANIMATION was wrong

The rule said "a screen reader re-announces a line every time it is rewritten,
so a progress spinner becomes a continuous stream of speech". Sampling
`last phrase` once a second against a counter rewriting `Working N` four times
a second gave:

```
t+1  | SPINNER TEST STARTING
t+2  | 4
t+3  | 8
t+4  | 3
t+5  | 7
t+6  | 2
t+7  | 6
t+8  | 1
t+9  | 5
t+10 | 9
```

VoiceOver diffs the line and announces only what changed. The word `Working` is
said once and never again. What arrives is a stream of bare digits with nothing
to attach them to, each one interrupting whatever was being read. The finding
stands; the stated mechanism did not.

## What this does not establish

One screen reader, one platform, one voice. NVDA and JAWS on Windows and Orca
on Linux have their own punctuation handling, and NVDA is the most used of
them — so "box-drawing is silent" is a fact about VoiceOver, not about screen
readers. The rules now say which behaviour was measured and where.

Nobody who relies on a screen reader has used this tool. A session driven by
someone who does would be worth more than all of the above.
