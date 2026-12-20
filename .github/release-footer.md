## Requirements

Go 1.24 or newer to build from source. One dependency,
[`creack/pty`](https://github.com/creack/pty). Tested on Linux and macOS,
against Go 1.24 and the current release, under the race detector.

## Worth knowing

`--help` alone is a shallow audit — progress bars and prompts live in the real
work, so reach it with `--cmd`. Each `--cmd` runs the tool for real, so don't
point it at anything destructive.

A clean report is not a claim of accessibility. Everything checked here is
mechanically checkable, and mechanically checkable faults are a minority of the
ones that matter — it finds the floor, not the ceiling. The
[README](https://github.com/Nessaek/cli-a11y#what-it-cant-do) is specific about
what it cannot do.
