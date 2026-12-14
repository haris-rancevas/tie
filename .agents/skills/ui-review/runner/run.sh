#!/usr/bin/env bash
# Only the launcher runs on the host. All builds and UI checks run in Docker.
set -euo pipefail
if [[ ${TIE_UI_DOCKER:-} != 1 ]]; then
    echo "Confirm the isolated Docker environment with TIE_UI_DOCKER=1" >&2
    exit 2
fi
if [[ $# != 3 ]]; then
    echo "Usage: bash run.sh BEFORE_DIR AFTER_DIR NEW_OUTPUT_DIR" >&2
    exit 2
fi
before=$(realpath "$1")
after=$(realpath "$2")
out="$(realpath "$(dirname "$3")")/$(basename "$3")"
scripts=$(dirname "$(realpath "$0")")
if [[ "$before" == "$after" || "$out/" == "$before/"* || "$out/" == "$after/"* ]]; then
    echo "Use distinct snapshots and an output directory outside both" >&2
    exit 2
fi
mkdir -m 700 "$out"
context=$(mktemp -d)
trap 'rm -rf "$context"' EXIT
mkdir "$context"/{before,after}
cp "$before"/go.{mod,sum} "$context/before/"
cp "$after"/go.{mod,sum} "$context/after/"
cp "$scripts"/{Dockerfile,capture.py} "$context/"
docker build --build-arg "RUN_UID=$(id -u)" --iidfile "$context/image" "$context"
image=$(cat "$context/image")
printf '%s\n' "$image" > "$out/image-id"
run() {
    local result_dir=$1
    shift
    docker run --rm --init --network none --cap-drop ALL --security-opt no-new-privileges \
        --user "$(id -u):$(id -g)" --shm-size 512m --pids-limit 512 \
        --mount "type=bind,src=$result_dir,dst=/results" "$@"
}
status=0
for side in before after; do
    mkdir "$out/$side"
    run "$out/$side" --mount "type=bind,src=${!side},dst=/source,readonly" \
        "$image" "$side" > "$out/$side.log" 2>&1 || status=1
    cat "$out/$side.log"
done
run "$out" "$image" pairs || status=1
exit "$status"
