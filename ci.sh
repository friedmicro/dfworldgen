#!/bin/bash
set -euo pipefail

clone_args=(--depth 1)
if [[ -n "${BRANCH:-}" ]]; then
  clone_args+=(--branch "$BRANCH")
fi
git clone "${clone_args[@]}" http://git.friedmicro-lab.org/Homelab_Infra_Prod/dfworldgen.git src
(cd src/api/webui && npm ci)
(cd src/api && CGO_ENABLED=0 go build -trimpath -o /dfworldgencatalog .)
/tools/garage-upload.sh dfworldgen-catalog api /dfworldgencatalog >/dev/null

./tools/pkgbuild --url http://control-plane-internal.venom:9006/aurbuilds dfworldgen-downloader
./docker.sh dfworldgen service
./docker.sh dfworldgen dfworldgen-catalog
