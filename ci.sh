#!/bin/bash
set -euo pipefail

clone_args=(--depth 1)
if [[ -n "${BRANCH:-}" ]]; then
  clone_args+=(--branch "$BRANCH")
fi
git clone "${clone_args[@]}" http://git.friedmicro-lab.org/Homelab_Infra_Public/dfworldgen.git src
(cd src/sources/dfworldgen-catalog/api/webui && npm ci)
(cd src/sources/dfworldgen-catalog && CGO_ENABLED=0 go build -trimpath -o /dfworldgencatalog ./api)
/tools/garage-upload.sh dfworldgen-catalog api /dfworldgencatalog >/dev/null

./tools/pkgbuild --url http://192.168.1.75:9001 dfworldgen-downloader
./docker.sh dfworldgen service
