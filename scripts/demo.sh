#!/bin/sh
# A disposable Linux profile for trying the TUI without a subscription.
set -eu

if [ "$(uname -s)" != Linux ]; then
    echo "This demo uses Linux XDG_CONFIG_HOME isolation." >&2
    exit 1
fi

cd "$(dirname "$0")/.."
arch=$(go env GOHOSTARCH)
sh ./build.sh linux "$arch"
client="./dist/linux-$arch/justray"

profile=$(mktemp -d /tmp/justray-demo.XXXXXXXX)
export XDG_CONFIG_HOME="$profile"
# Keep GNOME proxy changes in the temporary profile when trying System Proxy.
export GSETTINGS_BACKEND=keyfile
cleanup() {
    "$client" stop >/dev/null 2>&1 || [ "$?" -eq 2 ] || {
        echo "Could not stop the demo daemon. Profile retained in $profile" >&2
        return
    }
    rm -rf "$profile"
}
trap cleanup EXIT
trap 'exit 1' HUP INT TERM

mkdir -m 700 "$profile/justray"
echo '{"general":{"refresh_hours":0},"connection":{"port":28080,"proxy_type":"local"}}' > "$profile/justray/config.json"
"$client" sub add 'socks5://127.0.0.1:39101#Demo%20North' >/dev/null
"$client" sub add 'socks5://127.0.0.1:39102#Demo%20South' >/dev/null
"$client"
