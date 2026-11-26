#!/usr/bin/env bash
# check-copies.sh — compare the per-repo copies of shared vectors with the
# canonical files in lumi-spec.
#
# Usage: scripts/check-copies.sh [LUMI_ROOT]
#   LUMI_ROOT is the umbrella checkout holding server/, web-client/,
#   tui-client/ and apple-client/ (default: the parent of this repo, which
#   is right while lumi-spec sits at <umbrella>/spec).
#
# Each copy is reported as:
#   same     byte-identical to spec/            (safe to delete after wiring)
#   DIFFERS  content drifted                    (fails the script)
#   gone     no copy in the client repo         (the goal once the client
#            reads spec/vectors directly)
# Also checks that the empty-canvas constants in server, TUI and Apple
# match vectors/canvas/fixtures/empty-server.canvas.
#
# Exit: 0 when nothing differs, 1 when something differs, 2 on usage error.
set -euo pipefail

SPEC="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ROOT="${1:-${LUMI_ROOT:-$(cd "$SPEC/.." && pwd)}}"
if [[ ! -d "$ROOT" ]]; then
  echo "check-copies: $ROOT is not a directory" >&2
  exit 2
fi
for repo in web-client tui-client apple-client server; do
  [[ -d "$ROOT/$repo" ]] || echo "check-copies: warning: $ROOT/$repo not found (submodule not checked out?)" >&2
done

# client copy (relative to ROOT) <TAB> canonical file (relative to SPEC)
MAP=$(cat <<'EOF'
web-client/src/test/fixtures/bookstatus.cases.json	vectors/bookstatus/bookstatus.cases.json
apple-client/Tests/Fixtures/books/bookstatus.cases.json	vectors/bookstatus/bookstatus.cases.json
tui-client/books/testdata/bookstatus.web.cases.json	vectors/bookstatus/bookstatus.cases.json
tui-client/books/testdata/book-status.cases.json	vectors/bookstatus/legacy/book-status.apple-v0.cases.json
web-client/src/test/fixtures/kanban/archive.md	vectors/kanban/fixtures/archive.md
web-client/src/test/fixtures/kanban/basic.md	vectors/kanban/fixtures/basic.md
web-client/src/test/fixtures/kanban/body-only.md	vectors/kanban/fixtures/body-only.md
web-client/src/test/fixtures/kanban/crlf.md	vectors/kanban/fixtures/crlf.md
apple-client/Tests/Fixtures/kanban/archive.md	vectors/kanban/fixtures/archive.md
apple-client/Tests/Fixtures/kanban/basic.md	vectors/kanban/fixtures/basic.md
apple-client/Tests/Fixtures/kanban/body-only.md	vectors/kanban/fixtures/body-only.md
apple-client/Tests/Fixtures/kanban/crlf.md	vectors/kanban/fixtures/crlf.md
web-client/src/test/fixtures/canvas/empty.canvas	vectors/canvas/fixtures/empty.canvas
web-client/src/test/fixtures/canvas/obsidian.canvas	vectors/canvas/fixtures/obsidian.canvas
web-client/src/test/fixtures/canvas/pretty.canvas	vectors/canvas/fixtures/pretty.canvas
apple-client/Tests/Fixtures/canvas/empty.canvas	vectors/canvas/fixtures/empty.canvas
apple-client/Tests/Fixtures/canvas/obsidian.canvas	vectors/canvas/fixtures/obsidian.canvas
apple-client/Tests/Fixtures/canvas/pretty.canvas	vectors/canvas/fixtures/pretty.canvas
EOF
)

same=0 differs=0 gone=0
while IFS=$'\t' read -r copy canon; do
  [[ -n "$copy" ]] || continue
  if [[ ! -f "$SPEC/$canon" ]]; then
    echo "check-copies: canonical file missing: $canon" >&2
    exit 2
  fi
  if [[ ! -e "$ROOT/$copy" ]]; then
    printf 'gone     %s\n' "$copy"
    gone=$((gone + 1))
  elif cmp -s "$ROOT/$copy" "$SPEC/$canon"; then
    printf 'same     %s\n' "$copy"
    same=$((same + 1))
  else
    printf 'DIFFERS  %s  (vs spec/%s)\n' "$copy" "$canon"
    diff -u "$ROOT/$copy" "$SPEC/$canon" | sed -n '3,40p' | sed 's/^/         /' || true
    differs=$((differs + 1))
  fi
done <<<"$MAP"

# The empty-canvas byte contract (CRDT protocol §13.1), as source literals.
# printf turns the fixture into the escaped Go/Swift literal form.
lit=$(sed -e 's/\\/\\\\/g' -e 's/"/\\"/g' "$SPEC/vectors/canvas/fixtures/empty-server.canvas" | awk 'BEGIN{ORS="\\n"} {print}' | sed -e 's/\\n$//' -e 's/\t/\\t/g')
for src in server/internal/notes/notes.go tui-client/canvas/canvas.go apple-client/Sources/LumiKit/Filesystem/FileOperations.swift; do
  if [[ ! -f "$ROOT/$src" ]]; then
    printf 'gone     %s (empty-canvas constant)\n' "$src"
  elif grep -qF "\"$lit\"" "$ROOT/$src"; then
    printf 'same     %s (empty-canvas constant)\n' "$src"
  else
    printf 'DIFFERS  %s (empty-canvas constant is not "%s")\n' "$src" "$lit"
    differs=$((differs + 1))
  fi
done

echo "---"
echo "same: $same  differs: $differs  gone: $gone"
[[ $differs -eq 0 ]]
