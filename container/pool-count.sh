#!/bin/sh
# Small shell script to handle whether we have enough worlds in a directory.
# This is by searching for the catalog.json of each.

set -eu

DATA_DIR="${1:-${DATA_DIR:-/data}}"

if [ ! -d "$DATA_DIR" ]; then
  echo 0
  exit 0
fi

count=0
for d in "$DATA_DIR"/*/; do
  [ -d "$d" ] || continue
  name="${d%/}"
  name="${name##*/}"
  case "$name" in
    .*|*.tmp|*.old) continue ;;
  esac
  if [ -f "${d}catalog.json" ]; then
    count=$((count+1))
  fi
done

echo "$count"
exit 0
