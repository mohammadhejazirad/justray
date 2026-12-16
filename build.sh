#!/bin/sh
# Build the JustRay client and daemon together from any working directory.
set -eu

usage() {
    cat <<'HELP'
Usage: sh build.sh [--archive] [linux|windows|macos|all] [amd64|arm64|all]

Defaults to Linux and Windows on amd64. Outputs go to dist/<os>-<arch>/.
Use --archive to also create .tar.gz or .zip packages with SHA-256 files.

  sh build.sh linux
  sh build.sh windows arm64
  sh build.sh macos arm64
  sh build.sh --archive all all
HELP
}

archive=no
case ${1:-} in
    -h|--help) usage; exit 0 ;;
    --archive) archive=yes; shift ;;
esac
if [ "$#" -gt 2 ]; then usage >&2; exit 2; fi
case ${1:-} in
    '') systems='linux windows' ;;
    linux|windows|macos) systems=$1 ;;
    all) systems='linux windows macos' ;;
    *) usage >&2; exit 2 ;;
esac
case ${2:-amd64} in
    amd64|arm64) architectures=${2:-amd64} ;;
    all) architectures='amd64 arm64' ;;
    *) usage >&2; exit 2 ;;
esac

require_command() {
    if ! command -v "$1" >/dev/null 2>&1; then
        echo "Missing command: $1" >&2
        exit 1
    fi
}

require_command go
if [ "$archive" = yes ]; then
    require_command sha256sum
    case $systems in *linux*|*macos*) require_command tar; require_command gzip ;; esac
    case $systems in *windows*) require_command zip ;; esac
fi

cd "$(dirname "$0")"
tags=with_quic,with_utls,with_gvisor,with_xhttp,with_awg,badlinkname
export CGO_ENABLED=0
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
trap 'exit 1' HUP INT TERM
cp LICENSE "$stage/"
chmod 644 "$stage/LICENSE"

build_target() {
    export GOOS="$1" GOARCH="$2"
    target=$GOOS-$GOARCH
    if [ "$GOOS" = macos ]; then GOOS=darwin; fi
    out=dist/$target
    ext=
    daemon_flags='-s -w'
    if [ "$GOOS" = windows ]; then
        ext=.exe
        daemon_flags='-s -w -H=windowsgui'
    fi
    echo "Building $target"
    go build -mod=readonly -trimpath -buildvcs=false -tags="$tags" -ldflags="-s -w" \
        -o "$stage/justray$ext" ./cmd/justray
    go build -mod=readonly -trimpath -buildvcs=false -tags="$tags" -ldflags="$daemon_flags" \
        -o "$stage/justrayd$ext" ./cmd/justrayd

    mkdir -p "$out"
    if [ "$archive" = yes ]; then
        if [ "$GOOS" = windows ]; then
            package=justray-$target.zip
            (cd "$stage" && zip -q "$package" justray.exe justrayd.exe LICENSE)
        else
            package=justray-$target.tar.gz
            tar -czf "$stage/$package" -C "$stage" justray justrayd LICENSE
        fi
        mv "$stage/$package" dist/
        (cd dist && sha256sum "$package" > "$package.sha256")
        echo "Package saved to dist/$package"
    fi
    mv "$stage/justray$ext" "$stage/justrayd$ext" "$out/"
    echo "Binaries saved to $out/"
}

for system in $systems; do
    for arch in $architectures; do
        build_target "$system" "$arch"
    done
done
