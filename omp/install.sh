#!/usr/bin/env bash
# Install the OMP hooks (every hooks/*.ts except tests). OMP skips symlinks in
# its hooks folder, so hooks are copied, not linked: run this again after
# changing a hook, with --force to replace an installed copy that differs.
set -euo pipefail

SRC_DIR="$(cd "$(dirname "$0")" && pwd)/hooks"
AGENT_DIR="$HOME/.omp/agent"
DST_DIR="$AGENT_DIR/hooks/pre"
CONFIG="$AGENT_DIR/guards.json"
FORCE="${1:-}"
status=0

mkdir -p "$DST_DIR"

for src in "$SRC_DIR"/*.ts; do
  name="$(basename "$src")"
  case "$name" in *.test.ts) continue ;; esac
  dst="$DST_DIR/$name"

  if [ -L "$dst" ]; then
    echo "WARNING  $dst is a symlink; OMP skips symlinks, so it is not loaded. Replace it with a copy."
    status=1
  elif [ ! -e "$dst" ]; then
    cp "$src" "$dst"
    echo "installed $name"
  elif cmp -s "$src" "$dst"; then
    echo "ok       $name (up to date)"
  elif [ "$FORCE" = "--force" ]; then
    cp "$src" "$dst"
    echo "updated  $name"
  else
    echo "WARNING  $dst differs from hooks/$name; run with --force to replace it"
    status=1
  fi
done

if [ ! -f "$CONFIG" ]; then
  echo "note     no $CONFIG, so no extra directories are protected"
fi

exit "$status"
