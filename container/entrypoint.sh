#!/bin/sh
# Xvfb, display so we can run this headless as modern version of DF require a display due to the SDL
# dependency
export DISPLAY=${DISPLAY:-:99}

cd /app
CMD=${1:-render}
[ "$#" -gt 0 ] && shift

XPID=""
if ! xdpyinfo -display "$DISPLAY" >/dev/null 2>&1; then
  Xvfb "$DISPLAY" -screen 0 1280x800x24 >/tmp/xvfb.log 2>&1 &
  XPID=$!
  i=0
  while [ "$i" -lt 30 ]; do
    if xdpyinfo -display "$DISPLAY" >/dev/null 2>&1; then break; fi
    i=$((i+1)); sleep 0.2
  done
fi
if ! xdpyinfo -display "$DISPLAY" >/dev/null 2>&1; then
  echo "[FATAL: no X display on $DISPLAY (Xvfb did not start, see /tmp/xvfb.log)]" >&2
  tail -5 /tmp/xvfb.log >&2 2>/dev/null || true
  exit 1
fi
echo "[xvfb ready on $DISPLAY, pid ${XPID:-existing}]"

# Interactive/Debug subcommands
# Candidly this is just going to brute forced by an agent so the text parser works
# So these commands are largely here to give them a a hook into updating scripts as
# the game changes over the years
case "$CMD" in
  render) exec /usr/local/bin/render-entrypoint.sh "$@";;
  gen)
    # Fresh world each run: clear stale exports so only the new region survives.
    rm -f /app/region* /app/command\ line.txt
    /app/run_df -gen "$@"
    code=$?
    # Collect the exported files (world history, sites/pops, picture, gen params) into /out.
    mkdir -p /out
    if ! cp -f /app/region* "/app/command line.txt" /out/ 2>/dev/null; then
      echo "[gen FATAL: some exports (/app/region*, '/app/command line.txt') could not be copied to /out]" >&2
      rm -f /out/region* "/out/command line.txt"
      exit 1
    fi
    echo "[gen done, exit $code]"
    exit $code
    ;;
  df)   /app/run_df "$@";;
  shell) exec /bin/bash;;
  shot) import -display "$DISPLAY" -window root /tmp/screen.png; echo "[screenshot saved]";;
  *)    echo "unknown cmd: $CMD"; exit 2;;
esac
