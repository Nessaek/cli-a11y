#!/usr/bin/env bash
# Print the CHANGELOG section for one version, without its heading.
#
# Usage: scripts/release-notes.sh v0.2.0 [CHANGELOG.md]
#
# Exits 1 if there is no section for that version, which lets the release
# workflow fall back to GitHub's generated notes rather than shipping a
# release page that silently says nothing.
set -euo pipefail

version=${1:?usage: release-notes.sh <version> [changelog]}
changelog=${2:-CHANGELOG.md}

[ -f "$changelog" ] || { echo "no $changelog" >&2; exit 1; }

# Sections are "## v0.2.0 — 2026-12-20". Match on the version token alone so
# the date, and anything else on the heading, can change freely.
notes=$(awk -v want="$version" '
  /^## / {
    found = 0
    for (i = 2; i <= NF; i++) if ($i == want) found = 1
    inside = found
    next
  }
  inside { print }
' "$changelog")

# Trim blank lines from both ends.
notes=$(printf '%s\n' "$notes" | sed -e '/./,$!d' | sed -e :a -e '/^\n*$/{$d;N;ba' -e '}')

[ -n "$notes" ] || { echo "no section for $version in $changelog" >&2; exit 1; }
printf '%s\n' "$notes"
