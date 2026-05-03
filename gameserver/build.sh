#!/usr/bin/env bash
# Wrapper that copies a Unity-built Linux dedicated-server output tree into
# this directory's build/ subfolder and builds the prophunt-gameserver:dev
# image from the Dockerfile next to this script.
#
# Usage:
#   ./build.sh <unity-build-output-dir>
#
# <unity-build-output-dir> is the folder Unity produced when you ran the
# Linux Dedicated Server build (see ../docs/server-build.md). It must
# contain the .x86_64 binary plus the matching <name>_Data/ folder.
#
# Tag override:
#   IMAGE=prophunt-gameserver:1.2.3 ./build.sh /path/to/output

set -euo pipefail

if [[ $# -ne 1 ]]; then
  echo "usage: $0 <unity-build-output-dir>" >&2
  exit 2
fi

src="$1"
if [[ ! -d "$src" ]]; then
  echo "error: source directory not found: $src" >&2
  exit 1
fi

shopt -s nullglob
binaries=("$src"/*.x86_64)
if [[ ${#binaries[@]} -eq 0 ]]; then
  echo "error: no *.x86_64 binary found in $src" >&2
  echo "       did the Unity Dedicated Server build complete?" >&2
  exit 1
fi

here="$(cd "$(dirname "$0")" && pwd)"
build_dir="$here/build"

echo "[build.sh] cleaning $build_dir"
rm -rf "$build_dir"
mkdir -p "$build_dir"

echo "[build.sh] copying Unity output -> $build_dir"
cp -R "$src"/. "$build_dir"/

binary="$(basename "${binaries[0]}")"
chmod +x "$build_dir/$binary"

image="${IMAGE:-prophunt-gameserver:dev}"
echo "[build.sh] building image $image (PROPHUNT_SERVER_BIN=$binary)"
docker build \
  --build-arg "BIN=$binary" \
  -t "$image" \
  "$here"

echo "[build.sh] done. Run with:"
echo "  docker run --rm -p 7777:7777/udp -e PROPHUNT_SERVER_BIN=$binary $image"
