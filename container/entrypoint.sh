#!/bin/sh
# Xvfb, display so we can run this headless as modern version of DF require a display due to the SDL
# dependency
export DISPLAY=${DISPLAY:-:99}

cd /app
CMD=${1:-render}
[ "$#" -gt 0 ] && shift

case "$CMD" in
  render)
    # k8s Job path: one headless -gen + parse -> /data. render-entrypoint.sh
    # starts its own Xvfb, so hand off before we spawn a second one here.
    exec /usr/local/bin/render-entrypoint.sh "$@"
    ;;
esac

# Interactive/Debug subcommands
# Candidly this is just going to brute forced by an agent so the text parser works
# So these commands are largely here to give them a a hook into updating scripts as
# the game changes over the years
Xvfb :99 -screen 0 1280x800x24 >/tmp/xvfb.log 2>&1 &
XPID=$!
i=0
while [ "$i" -lt 30 ]; do
  if xdpyinfo -display "$DISPLAY" >/dev/null 2>&1; then break; fi
  i=$((i+1)); sleep 0.2
done
echo "[xvfb ready on $DISPLAY, pid $XPID]"

case "$CMD" in
  gen)
    # Fresh world each run: clear stale exports so only the new region survives.
    rm -f /app/region* /app/command\ line.txt
    /app/run_df -gen "$@"
    code=$?
    # Collect the exported files (world history, sites/pops, picture, gen params) into /out.
    mkdir -p /out
    cp -f /app/region* /app/command\ line.txt /out/ 2>/dev/null
    echo "[gen done, exit $code]"
    exit $code
    ;;
  df)   /app/run_df "$@";;
  shell) exec /bin/bash;;
  shot) import -display "$DISPLAY" -window root /tmp/screen.png; echo "[screenshot saved]";;
  *)    echo "unknown cmd: $CMD"; exit 2;;
esac
