# JustRay README for coding agents

JustRay is a Go terminal client with a separate background daemon. The checkout builds two executables. Use the local binaries when verifying a change. The install scripts and package managers in the public README fetch upstream releases.

## Build and test

Use the Go version in `go.mod` or a newer supported toolchain. Run commands from the repository root. The tags match the project CI and enable the supported protocol implementations.

```sh
export GOFLAGS='-buildvcs=false -trimpath -tags=with_quic,with_utls,with_gvisor,with_xhttp,with_awg,badlinkname'
go test -count=1 ./internal/client/tui/...
go vet ./...
go test -count=1 -vet=all ./...
sh build.sh linux amd64
```

On Linux, use `go test -race -count=1 -vet=all ./...` for the concurrency checks. Run `gofmt` on edited Go files and `git diff --check` before handing off changes. See [CONTRIBUTING.md](CONTRIBUTING.md) for linting and contribution conventions.

Use `sh build.sh windows amd64` to cross-compile from Linux. Use `sh build.sh --archive all all` to package both amd64 and arm64 targets. Verify checksums with `(cd dist && sha256sum -c *.sha256)`. Each target directory under `dist/` contains a matching client and daemon. Keep build artifacts out of Git.

## Repository history

The personal `main` branch starts with an import of [luynrs/justray at 00ffa0a](https://github.com/luynrs/justray/commit/00ffa0ab18d8cd9bc75cc5c00c7246be169a0add). The Go module path still matches the source project. In the original local checkout, `origin` points to the personal repository and `upstream` is fetch-only. Compare new upstream changes against `upstream-base` before applying selected commits. These extra local refs are absent in fresh clones. The inherited GoReleaser configuration targets upstream registries, so its release workflow only runs in the original repository.

## Where to make changes

| Area | Entry points |
| --- | --- |
| CLI and daemon startup | `cmd/justray`, `internal/client/cli/root.go`, `cmd/justrayd` |
| Bubble Tea state and events | `internal/client/tui/model.go`, `update.go`, `msg.go` |
| Connection commands and shortcuts | `internal/client/tui/actions.go`, `update.go`, `navigation/keys.go` |
| Rendering and interactions | `internal/client/tui/view.go`, `help.go`, `modal.go`, `tree/`, `style/`, `settings/` |
| IPC requests and snapshots | `internal/ipc`, `internal/daemon/server`, `internal/daemon/core` |
| Node imports and runtime | `internal/parser`, `internal/daemon/subscription`, `internal/daemon/connection`, `internal/engine` |
| Settings and persistence | `internal/domain/settings.go`, `internal/daemon/store`, `internal/platform` |

The client sends IPC requests from Bubble Tea commands. The daemon publishes connection state through `Watch`. Keep UI updates in the model's update loop and use the full node reference, including its subscription ID. The cursor and active node can be different. The daemon retains the last selected reference after a disconnect.

Handle new list shortcuts after modal, settings and filter input. Update the footer, the `?` overlay, relevant README tables and tests together. Preserve the ASCII fallback and size text by terminal cell width. If changing a layout, check its mouse hit targets as well.

## Local verification

On Linux, run `sh scripts/demo.sh` for a disposable profile with two loopback examples. Keep the demo in local Proxy mode. The script runs both binaries, then stops the demo daemon and removes its temporary data on exit. Its dummy upstreams exercise connection state only.

1. Select the first node with `↓` and press `Enter` twice. The second press should leave the connection active.
2. Move to the other node and press `x`. Confirm that the cursor stays put and the status becomes disconnected. Press `c` to reconnect to the first node.
3. Enter `/zzx` and confirm that typing `x` only edits the filter. Apply with `Enter`, then disconnect with `x` from the empty list.
4. Reconnect with `c` and press `f` to reveal the active node. Check `?`, narrow windows and the Force TTY setting.

On Linux amd64, `./dist/linux-amd64/justray` uses the OS user configuration directory. The daemon normally outlives the TUI. Use `./dist/linux-amd64/justray status --json`, `./dist/linux-amd64/justray down` and `./dist/linux-amd64/justray stop` with the same profile. A running daemon can keep using an earlier build until restarted. On Linux, check for a NixOS wrapper at `/run/wrappers/bin/justrayd` if a local daemon build appears to be ignored.

Keep real subscription URLs, credentials, configuration files and logs out of fixtures and version control. Use synthetic data for tests. The release version in `internal/version/version.go` participates in IPC compatibility checks.
