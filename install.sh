#!/bin/sh

set -efu

repo="https://github.com/mohammadhejazirad/justray"
requested="${JUSTRAY_VERSION:-latest}"

log() {
	printf '%s\n' "$1"
}

fail() {
	printf '%s\n' "$1" >&2
	exit 1
}

case "$(uname -s)" in
	Linux) os=linux ;;
	Darwin) os=macos ;;
	*) fail "Unsupported OS: $(uname -s)" ;;
esac

case "$(uname -m)" in
	x86_64|amd64) arch=amd64 ;;
	arm64|aarch64) arch=arm64 ;;
	*) fail "Unsupported arch: $(uname -m)" ;;
esac

case "$requested" in
	latest) base="$repo/releases/latest/download" ;;
	*)
		requested=${requested#v}
		printf '%s\n' "$requested" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$' || fail "Expected a release such as v1.10.0"
		base="$repo/releases/download/v$requested"
		;;
esac

dir="${JUSTRAY_DIRECTORY:-$HOME/.local/bin}"
if [ -z "${JUSTRAY_DIRECTORY:-}" ]; then
	for candidate in "$HOME/.local/bin" "$HOME/bin" /usr/local/bin; do
		case ":$PATH:" in
			*":$candidate:"*) ;;
			*) continue ;;
		esac
		[ "$candidate" = /usr/local/bin ] || mkdir -p "$candidate" 2>/dev/null || continue
		[ -d "$candidate" ] && [ -w "$candidate" ] || continue
		dir="$candidate"
		break
	done
fi

mkdir -p "$dir" 2>/dev/null || fail "Cannot create directory $dir"
[ -w "$dir" ] || fail "Cannot write to $dir"
dir=$(cd "$dir" && pwd -P)

tmp=$(mktemp -d "$dir/.justray.XXXXXXXX") || fail "Cannot create temporary directory in $dir"
binaries="justrayd justray jray"
installed=""

cleanup() {
	for binary in $installed; do
		if [ -e "$tmp/old/$binary" ] || [ -L "$tmp/old/$binary" ]; then
			mv -f "$tmp/old/$binary" "$dir/$binary" || {
				log "Restore the backup from $tmp/old"
				return
			}
		else
			rm -f "$dir/$binary"
		fi
	done
	rm -rf "$tmp"
}

trap cleanup EXIT
trap 'exit 1' HUP INT TERM

log "Checking releases from $repo..."

checksums="$tmp/checksums.txt"
curl -fsSL --retry 3 --proto '=https' "$base/checksums.txt" -o "$checksums" || fail "Failed to fetch release metadata"

line=$(
	awk -v platform="${os}-${arch}" '
		length($1) == 64 && $1 ~ /^[[:xdigit:]]+$/ {
			sub(/^\*/, "", $2)
			if ($2 ~ ("^justray-[0-9]+[.][0-9]+[.][0-9]+-" platform "[.]tar[.]gz$")) print tolower($1), $2
		}
	' "$checksums"
)

# shellcheck disable=SC2086
set -- $line
[ "$#" -eq 2 ] || fail "Expected exactly one release for ${os}/${arch}"

expected="$1"
archive="$2"

version=${archive#justray-}
version=${version%-"$os-$arch.tar.gz"}
[ "$requested" = latest ] || [ "$requested" = "$version" ] || fail "Release version mismatch"
base="$repo/releases/download/v$version"
log "Found v$version for ${os}/${arch}"

log "Downloading..."
curl -fsSL --retry 3 --proto '=https' "$base/$archive" -o "$tmp/$archive" || fail "Failed to download $archive"

if command -v sha256sum >/dev/null 2>&1; then
	actual=$(sha256sum < "$tmp/$archive" | awk '{print $1}')
elif command -v shasum >/dev/null 2>&1; then
	actual=$(shasum -a 256 < "$tmp/$archive" | awk '{print $1}')
else
	fail "sha256sum or shasum is required"
fi

[ "$actual" = "$expected" ] || fail "Checksum mismatch"

mkdir -p "$tmp/out"
tar -xzf "$tmp/$archive" -C "$tmp/out" justray justrayd || fail "Failed to extract archive"

for binary in justray justrayd; do
	[ -f "$tmp/out/$binary" ] && [ ! -L "$tmp/out/$binary" ] || fail "Invalid or missing $binary"
done
chmod 755 "$tmp/out/justray" "$tmp/out/justrayd"
ln -sf justray "$tmp/out/jray"

if cmp -s "$tmp/out/justray" "$dir/justray" && cmp -s "$tmp/out/justrayd" "$dir/justrayd" &&
	[ -x "$dir/justray" ] && [ -x "$dir/justrayd" ] && [ "$(readlink "$dir/jray" 2>/dev/null)" = justray ]; then
	log "JustRay v$version is already installed in $dir"
	exit 0
fi

# Keep a rollback copy next to the destination. Never stop a running proxy
# during a download or overwrite the executable that is currently running.
mkdir "$tmp/old"
for binary in $binaries; do
	[ ! -d "$dir/$binary" ] || fail "$dir/$binary is a directory"
	if [ -e "$dir/$binary" ] || [ -L "$dir/$binary" ]; then
		cp -pP "$dir/$binary" "$tmp/old/$binary"
	fi
done

log "Installing..."
for binary in $binaries; do
	installed="$binary $installed"
	mv -f "$tmp/out/$binary" "$dir/$binary" || fail "Failed to install $binary"
done
installed=""

log "Installed JustRay v$version in $dir. Reopen JustRay to use the new version."

case ":$PATH:" in
	*":$dir:"*)
		printf '\nRun justray or jray.\n'
		;;
	*)
		printf '\nAdd %s to your PATH, then run justray or jray.\n' "$dir"
		;;
esac
