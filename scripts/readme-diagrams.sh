#!/usr/bin/env bash
# Regenerate the README "How it works" diagram from assets/readme/source/how-it-works.json.
# Usage: scripts/readme-diagrams.sh
# Env:   ARCHIFY  Archify skill directory (default: ~/.claude/skills/archify)
# Set meta.repository.revision in the source JSON to a commit with the cited lines:
# finalize verifies every cited source range against that revision.
set -euo pipefail

ARCHIFY="${ARCHIFY:-$HOME/.claude/skills/archify}"
SRC="assets/readme/source/how-it-works.json"
OUT_DIR="assets/readme"
WORK_DIR=".archify"

cd "$(git rev-parse --show-toplevel)"

if [ ! -f "$ARCHIFY/bin/archify.mjs" ]; then
    echo "archify not found at $ARCHIFY (set ARCHIFY=/path/to/archify)" >&2
    exit 1
fi

mkdir -p "$WORK_DIR"
trap 'rm -rf "${WORK_DIR:?}"' EXIT

if ! node "$ARCHIFY/bin/archify.mjs" finalize dataflow "$SRC" "$WORK_DIR/how-it-works.html" \
    --repo-root . --quality showcase --json >"$WORK_DIR/finalize.json"; then
    cat "$WORK_DIR/finalize.json" >&2
    exit 1
fi
echo "finalize passed: $SRC"

for theme in light dark; do
    node "$ARCHIFY/bin/export-svg.mjs" "$WORK_DIR/how-it-works.html" "$WORK_DIR/how-it-works-$theme.svg" "$theme"
    mv -f "$WORK_DIR/how-it-works-$theme.svg" "$OUT_DIR/how-it-works-$theme.svg"
done
echo "Updated $OUT_DIR/how-it-works-light.svg and $OUT_DIR/how-it-works-dark.svg"
