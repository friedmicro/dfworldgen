#!/bin/sh
# Render the worlds; this is the automated job
# This is designed to check how many there are and render 1 of each preset if below the count.
# You can either have this dispatched in k8s or run in a loop on one or more boxes with or without
# a network share.
set -eu

DATA_DIR="${DATA_DIR:-/data}"
AGES="${AGES:-50 100 250 500 1000}"
POOL_TARGET="${POOL_TARGET:-30}"

export DISPLAY=${DISPLAY:-:99}

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

Xvfb :99 -screen 0 1280x800x24 >/tmp/xvfb.log 2>&1 &
XPID=$!
i=0
while [ "$i" -lt 30 ]; do
  if xdpyinfo -display "$DISPLAY" >/dev/null 2>&1; then break; fi
  i=$((i+1)); sleep 0.2
done
echo "[render] xvfb ready on $DISPLAY (pid $XPID)"

# Handle custom presets
mkdir -p /app/prefs
cp -f /opt/dfworldgen/presets/world_gen.txt /app/prefs/world_gen.txt
echo "[render] installed per-age presets -> /app/prefs/world_gen.txt"

for AGE in $AGES; do
  AGE_PRESET="LARGE REGION $AGE"
  AGE_DIR="$DATA_DIR/$AGE"
  mkdir -p "$AGE_DIR"

  HAVE="$(/usr/local/bin/pool-count.sh "$AGE_DIR" 2>/dev/null || echo 0)"
  echo "[render] age=$AGE pool has $HAVE / $POOL_TARGET worlds (data_dir=$AGE_DIR)"
  if [ "$HAVE" -ge "$POOL_TARGET" ]; then
    echo "[render] age $AGE full ($HAVE >= $POOL_TARGET); skipping this age"
    continue
  fi

  echo "[render] === age $AGE: preset='$AGE_PRESET' seed=RANDOM ==="

  cd /app
  # Clear prior exports AND the in-progress gen save folder. DF will fail the generation otherwise.
  find /app -type d -name save -not -path "/app/data/*" -exec rm -rf {} + 2>/dev/null || true
  find /app -type d -name "region*" -not -path "/app/data/*" -exec rm -rf {} + 2>/dev/null || true
  find /app -type f -name "region*" -not -path "/app/data/*" -delete 2>/dev/null || true
  set +e
  # Find the binary as it's not in the path
  DF_BIN=""
  [ -x /app/dwarfort ] && DF_BIN=/app/dwarfort
  if [ -z "$DF_BIN" ]; then
    for n in dwarfort dwarffortress; do
      DF_BIN="$(command -v "$n" 2>/dev/null || true)"
      [ -n "$DF_BIN" ] && break
    done
  fi
  if [ -z "$DF_BIN" ]; then
    DF_BIN="$(find /app -maxdepth 4 -type f \( -name dwarfort -o -name dwarffortress \) 2>/dev/null | head -1)"
  fi
  if [ -z "$DF_BIN" ]; then
    echo "[render] FATAL: DF binary not found (tried /app/dwarfort, dwarfort, dwarffortress)" >&2
    find /app -maxdepth 3 -type f -executable 2>/dev/null >&2 || true
    continue
  fi
  echo "[render] using DF binary: $DF_BIN"
  "$DF_BIN" -gen 1 RANDOM "$AGE_PRESET" >/tmp/gen.log 2>&1
  GEN_CODE=$?
  set -e
  if [ "$GEN_CODE" -ne 0 ]; then
    echo "[render] FATAL: dwarffortress -gen exited $GEN_CODE (age $AGE)" >&2
    tail -5 /tmp/gen.log >&2 2>/dev/null || true
    ERR_DIR="$DATA_DIR/_errors/${AGE}-$(hostname)"
    mkdir -p "$ERR_DIR"
    cp -f /app/errorlog.txt /app/gamelog.txt "$ERR_DIR/" 2>/dev/null || true
    [ -f /app/errorlog.txt ] && cat /app/errorlog.txt >&2 2>/dev/null || true
    continue
  fi
  echo "[render] dwarffortress -gen exited cleanly (age $AGE)"

  # Wait for the save binary to finish writing. We have to wait on the binary to close
  # as the logs will log this potentially minutes before the full world is on disk.
  SAVE_ROOT="/root/.local/share/Bay 12 Games/Dwarf Fortress/save"
  WD="$(ls "$SAVE_ROOT"/*/world.dat 2>/dev/null | head -1)"
  if [ -n "$WD" ]; then
    prev=""; stable=0
    for i in $(seq 1 60); do
      cur="$(stat -c '%s-%Y' "$WD" 2>/dev/null || echo none)"
      if [ "$cur" = "$prev" ] && [ "$cur" != "none" ]; then
        stable=$((stable+1))
      else
        stable=0
      fi
      prev="$cur"
      [ "$stable" -ge 3 ] && break
      sleep 3
    done
    echo "[render] world.dat stable ($cur); save closed"
  else
    echo "[render] WARN: no world.dat found under $SAVE_ROOT; proceeding" >&2
  fi
  sleep 60

  # Logging for if anything breaks
  echo "[render] === full /app tree before copy to network (age $AGE) ===" >&2
  find /app | sort >&2
  echo "[render] === end tree ===" >&2
  echo "[render] === full /root tree (age $AGE) ===" >&2
  find /root 2>/dev/null | sort >&2
  echo "[render] === end /root tree ===" >&2

  # Copy to data location
  rm -rf "$WORK/world"; mkdir -p "$WORK/world"
  cp -f /app/region*-world_*.txt "/app/command line.txt" /app/gamelog.txt "$WORK/world/" 2>/dev/null || true
  # Generation of region txt information varies...copy everything so we can parse it best effort
  for f in /app/region*.txt; do [ -e "$f" ] && cp -f "$f" "$WORK/world/" 2>/dev/null || true; done

  # Copy the save
  SAVE_ROOT="/root/.local/share/Bay 12 Games/Dwarf Fortress/save"
  if [ -d "$SAVE_ROOT" ]; then
    mkdir -p "$WORK/world/save"
    cp -r "$SAVE_ROOT"/* "$WORK/world/save/" 2>/dev/null
    # Compress the save/ folder for easy transfer
    tar -czf "$WORK/world/save.tar.gz" -C "$WORK/world" save 2>/dev/null
    rm -rf "$WORK/world/save"  # Remove uncompressed copy
    echo "[render] copied and compressed save from $SAVE_ROOT" >&2
    # Clean up DF's save location so the next gen starts fresh
    rm -rf "/root/.local/share/Bay 12 Games" 2>/dev/null
  fi

  # Render the map BMP into a PNG so the catalog to load it
  for i in $(seq 1 15); do
    MAP_SRC="$(ls /app/region*-detailed.bmp 2>/dev/null | head -1)"
    [ -n "$MAP_SRC" ] && break
    sleep 2
  done
  if [ -n "$MAP_SRC" ]; then
    if convert "$MAP_SRC" "$WORK/world/world_map.png" 2>/dev/null; then
      echo "[render] world map: $MAP_SRC -> world_map.png"
    else
      echo "[render] WARN: map convert failed; shipping bmp as-is" >&2
      cp -f "$MAP_SRC" "$WORK/world/world_map.bmp" 2>/dev/null || true
    fi
  fi

  if ! ls "$WORK/world"/region*-world_history.txt >/dev/null 2>&1; then
    echo "[render] FATAL: no world_history export produced (gen failed? age $AGE)" >&2
    continue
  fi

  # Process the world into a working directory we can load and with a catalog.json containing
  # readable information for our services.
  python3 /usr/local/bin/parse_world.py "$WORK/world" --write

  SLUG="$(python3 - "$WORK/world/catalog.json" <<'PY'
import json, re, sys
cat = json.load(open(sys.argv[1], encoding="utf-8"))
name = cat.get("world_name") or "world"
slug = re.sub(r"[^a-z0-9]+", "-", name.lower()).strip("-") or "world"
print(slug)
PY
  )"

  ACTUAL_SEED="$(python3 - "$WORK/world/catalog.json" <<'PY'
import json, sys
cat = json.load(open(sys.argv[1], encoding="utf-8"))
s = (cat.get("seeds") or {}).get("seed")
print(s if s is not None else "")
PY
  )"
  [ -z "$ACTUAL_SEED" ] && ACTUAL_SEED="$(date +%s)"
  DEST="$AGE_DIR/${SLUG}-${ACTUAL_SEED}"

  # Copy new upload to network location
  mkdir -p "$AGE_DIR"
  rm -rf "$DEST.tmp"
  mv "$WORK/world" "$DEST.tmp"

  # In the edge case the world already exists move is to .old...this can happen if the world seed is fixed.
  if [ -e "$DEST" ]; then
    rm -rf "$DEST.old"
    mv "$DEST" "$DEST.old"
  fi
  mv "$DEST.tmp" "$DEST"
  rm -rf "$DEST.old"
  echo "[render] wrote $DEST"
  cat "$DEST/catalog.json" | python3 -c 'import json,sys; c=json.load(sys.stdin); print("[render] world=%s sites=%s civs=%s pop=%s"%(c["world_name"],c["sites"]["count"],len(c["civs"]),c["population"]["world"]))'
done

echo "[render] all ages processed: $AGES"
