<p align="center">
  <img src=".github/assets/text.png" width="512" alt="JustRay">
</p>

<p align="center">
  <img alt="Platforms" src="https://img.shields.io/badge/platform-linux%20%7C%20macOS%20%7C%20windows-cba6f7?style=for-the-badge&logo=linux&logoColor=white&labelColor=1e1e2e">
</p>

<p align="center">
  An unofficial fork of <a href="https://github.com/luynrs/justray">luynrs/justray</a>, a terminal VPN and proxy client for Linux, macOS and Windows.
</p>

<p align="center">
  <a href="README.md">English</a> / <a href=".github/docs/README.RU.md">Русский</a> / <a href=".github/docs/README.CN.md">简体中文</a> / <a href=".github/docs/README.FA.md">فارسی</a>
</p>

<p align="center">
  <a href="#install-or-update">Install or update</a> ·
  <a href="#connection-modes">Connection modes</a> ·
  <a href="#keybinds">Shortcuts</a> ·
  <a href="#screenshots">Screenshots</a>
</p>

![JustRay v1.10.1 connects to Amsterdam, moves the cursor to London, disconnects with x, then reconnects with c and opens the shortcut guide](.github/assets/tui.gif)

**JustRay v1.10.1 with sample nodes.** Press <kbd>Enter</kbd> to connect to Amsterdam. Move down to London and press <kbd>x</kbd> to disconnect without scrolling back. Press <kbd>c</kbd> to reconnect to Amsterdam, <kbd>f</kbd> to jump to its row or <kbd>?</kbd> to see all shortcuts.

### Origin and changes

The original JustRay project is maintained by [luynrs and contributors](https://github.com/luynrs/justray/graphs/contributors). On **16 December 2026**, [mohammadhejazirad](https://github.com/mohammadhejazirad) imported [upstream commit `00ffa0a`](https://github.com/luynrs/justray/commit/00ffa0ab18d8cd9bc75cc5c00c7246be169a0add) and modified it under [GNU GPL v3](LICENSE). This fork has its own releases and version numbers.

| What changed in this fork | How to use it |
| --- | --- |
| Separate connection keys | Press `Enter` to connect or switch nodes, `x` to disconnect from any row, `c` to reconnect and `f` to find the active node. |
| Three modes in the title bar | Select Proxy, System Proxy or TUN with a click or use `m` and `Shift+M`. System Proxy was previously a setting under Proxy. |
| Direct access to the shared proxy port | Press `p` to edit the port for Proxy and System Proxy. The default remains `10808`. |
| Terminal display and help | See the active node, connection time and port when space allows. Press `?` for the updated shortcuts. |
| Builds and releases | Run [build.sh](build.sh) locally or download [builds for amd64 and arm64](https://github.com/mohammadhejazirad/justray/releases) after the checks pass on each push to `main`. |

[Compare this fork with the original import](https://github.com/mohammadhejazirad/justray/compare/36d1a7b10c1b64d86357226280eb69b1074d8824...main) · [Original repository](https://github.com/luynrs/justray) · [Persian guide](.github/docs/README.FA.md)

### Features

- **Modern protocols:** VMess, VLESS (including XHTTP), Trojan, WireGuard/AmneziaWG, Shadowsocks, Hysteria 1/2, TUIC, AnyTLS, SOCKS5 and others
- **Flexible:** import subscriptions from raw links or Clash/Mihomo YAML, sing-box or Xray JSON with automatic refresh and a wide range of settings
- **Headless:** the daemon and embedded sing-box core run independently from the TUI, keeping connections alive after you detach
- **Lightweight:** 50 MB binary using about 50 MB of RAM
- **Rule-based routing:** rules for apps, domains, wildcard patterns and GeoIP/GeoSite
- **Cross-platform:** runs in modern terminals on Linux, macOS 13+, and Windows 1803+

### Install or update

The installers download the latest stable [mohammadhejazirad/justray release](https://github.com/mohammadhejazirad/justray/releases/latest), verify its SHA-256 checksum and replace the client and daemon together. Run the same command for a new installation or to **upgrade from 1.9.7 or 1.10.0**. Your settings and subscriptions stay in place.

**Linux and macOS**

```sh
curl -fsSL https://raw.githubusercontent.com/mohammadhejazirad/justray/main/install.sh | sh
```

**Windows PowerShell**

```powershell
irm https://raw.githubusercontent.com/mohammadhejazirad/justray/main/install.ps1 | iex
```

Open a new terminal and run `justray --version`. The release link should point to `mohammadhejazirad/justray`. If an older copy still runs, use `type -a justray` or `Get-Command justray -All` to see which installation comes first on PATH. The default user directories are `~/.local/bin` and `%LOCALAPPDATA%\justray`. Set `JUSTRAY_DIRECTORY` to choose another folder.

#### Update from the terminal

Starting with v1.10.1, use the following commands to check for a release, install it, then verify the result. Older versions can always use the installer above.

```sh
justray update --check
justray update
justray --version
```

`--check` only reports versions. The updater skips equal or older versions and installs next to the executable you launched. For a package-managed installation, upgrade with the matching DEB or RPM from [Releases](https://github.com/mohammadhejazirad/justray/releases) through your package manager.

![JustRay on Linux reports v1.10.1 as both the installed and latest version after running justray update --check](.github/assets/screenshots/update.png)

The installer leaves a running daemon alone. Quit and reopen JustRay after updating. A version change can restart the daemon on the next launch. Run `justray up` to reconnect to the last node if needed.

#### Install a specific release

In a checkout of this repository, use `JUSTRAY_VERSION=v1.10.1 sh install.sh` on Linux or macOS. In PowerShell, set `$env:JUSTRAY_VERSION = 'v1.10.1'`, run `.\install.ps1`, then use `Remove-Item Env:JUSTRAY_VERSION` to return to the latest version.

### Download a release

Open [Releases](https://github.com/mohammadhejazirad/justray/releases/latest). Choose amd64 for Intel or AMD machines and arm64 for Apple silicon or other ARM64 devices. Each archive contains both `justray` and `justrayd`. Keep them together and replace both when upgrading.

After the tests pass on each push to `main`, GitHub Actions publishes Windows ZIP files, macOS and Linux tarballs, Debian and RPM packages, and `checksums.txt`. You can also download the Linux amd64 package with an authenticated GitHub CLI.

```sh
gh release download --repo mohammadhejazirad/justray --pattern '*-linux-amd64.tar.gz' --pattern checksums.txt
sha256sum --check --ignore-missing checksums.txt
```

### Try this checkout

Use Go 1.27.3 or newer. On Linux, run `sh scripts/demo.sh` to build both binaries and open a temporary profile with two example nodes. Press `↓`, `Enter`, `↓`, then `x` to try disconnecting from another row. The demo uses local proxy port 28080 and dummy SOCKS endpoints. It exercises the UI and daemon without providing internet access. Quitting the demo stops its daemon and removes its profile.

### Build Linux, Windows and macOS binaries

Run [build.sh](build.sh) with a POSIX shell from the repository root. You can build all three targets on Linux. For Windows hosts, use Git Bash with Go installed or run the script in WSL.

| Command | Output |
| --- | --- |
| `sh build.sh` | Linux and Windows, both on amd64 |
| `sh build.sh linux` | `dist/linux-amd64/justray` and `justrayd` |
| `sh build.sh windows` | `dist/windows-amd64/justray.exe` and `justrayd.exe` |
| `sh build.sh linux arm64` | Linux for ARM64 |
| `sh build.sh macos arm64` | macOS on Apple silicon in `dist/macos-arm64/` |
| `sh build.sh --archive all all` | All three platforms for amd64 and arm64, including archives and checksums |

Keep both executables in the same directory. To use your regular profile, start `./dist/linux-amd64/justray` on Linux or `.\dist\windows-amd64\justray.exe` in Windows PowerShell. Substitute `arm64` for ARM machines.

The optional `--archive` flag needs `sha256sum`, plus `tar` and `gzip` for Linux and macOS packages or `zip` for Windows packages. Each archive under `dist/` includes the client, the daemon and the license. Verify generated archives with `(cd dist && sha256sum -c *.sha256)`. Run `sh build.sh --help` for all options.

See the [agent guide](AGENTS.md) for the code map and test commands.

### Usage

Run `justray`, press `a` to add a subscription or node, then select a node and press `Enter`. Pressing `Enter` on the active node keeps it connected. On a subscription header, it folds or expands the group.

Press **`x`** anywhere in the main list to disconnect, even if a filter hides the active node. While typing a filter, press `Enter` to apply it before using shortcuts. Use `c` to reconnect to the last node or `f` to find the active node. Finding the active node clears a filter only when it hides the node. Press `q` to leave the TUI with the daemon still running.

The installers also provide the short command `jray`.

#### Connection modes

Click a mode in the title bar or use `m` to move forward and `Shift+M` to move backward. The selection persists across restarts. Changing the mode while disconnected sets the next connection mode.

| Mode | CLI flag | Behavior |
| --- | --- | --- |
| Proxy | `--proxy` | Configure your app to use the local HTTP or SOCKS5 proxy at `127.0.0.1:10808` by default. |
| System Proxy | `--system-proxy` | JustRay sets the OS proxy for apps that follow system settings. Disconnecting or switching away disables it. Previous manual proxy settings may need to be reapplied. |
| TUN | `--tun` | Routes traffic through a virtual network interface, including apps that ignore proxy settings. May require administrator privileges. |

Press `p` or open **Settings → Connection** to edit the shared proxy port. Press `Ctrl+U` to clear the field, type a free port from 1 through 65535, then press `Enter` to apply and `Esc` to save. Leave it empty to restore `10808`. A saved change updates the listener and, in System Proxy mode, the OS settings immediately.

![Switching between Proxy, System Proxy and TUN, then using p to change the shared port from 28080 to 28081](.github/assets/modes.gif)

The demo uses custom ports. After connecting in **System Proxy** mode, look for `port 28081` in the status bar.

#### Connection commands

- `justray up [<node> | --regex <node>] [--proxy | --system-proxy | --tun]`: start the daemon and connect
- `justray down`: disconnect
- `justray stop`: stop the daemon
- `justray probe [sub | id | name]`: probe node latencies
- `justray status [--json]`: show connection status
- `justray logs [daemon | engine] [-f]`: view logs

#### Subscriptions & Nodes

`justray subscription <command>` or `justray sub <command>`

- `add <url>`: add a subscription or raw protocol link
- `remove <id | name>`: remove a subscription by ID or name
- `refresh [id | name]`: refresh subscriptions
- `list [--json]`: list subscriptions and nodes

#### Additional

- `-h`, `--help`: show help
- `-v`, `--version`: show the current version

### Keybinds

| **Key**      | **Action**              | **Key**       | **Action**             |
| ------------ | ----------------------- | ------------- | ----------------------- |
| `↑/↓`, `k/j`   | Navigate                    | `Shift+↑/↓`   | Reorder subscriptions  |
| `←/→`, `h/l`   | Fold / expand               | `Enter`       | Connect / switch nodes |
| `x`            | Disconnect from any row     | `c`           | Reconnect last node    |
| `f`            | Find active node            | `Esc`         | Clear filter           |
| `Home` / `End` | Jump to top / bottom        | `/`           | Filter nodes           |
| `t` / `T`      | Ping selected / all         | `r` / `R`     | Refresh selected / all |
| `m` / `M`      | Next / previous mode        | `p`           | Edit shared proxy port |
| `?`            | Show help                   |               |                        |
| `a`            | Add subscription / node     | `d`           | Delete subscription    |
| `o`            | Open settings               | `Tab`         | Switch settings tabs   |
| `Esc`          | Save settings / cancel edit | `q`, `Ctrl+C` | Exit TUI               |

### Screenshots

These screens show [JustRay v1.10.1](https://github.com/mohammadhejazirad/justray/releases/tag/v1.10.1) with sample subscriptions. Select an image to see it at full size.

| Proxy | System Proxy |
|:---:|:---:|
| ![Active Amsterdam node and subscription usage](.github/assets/screenshots/main.png) | ![System Proxy connected on port 28081](.github/assets/screenshots/system.png) |
| **Add a subscription** · `a` | **Edit the proxy port** · `p` |
| ![Adding a sample subscription URL](.github/assets/screenshots/add.png) | ![Editing the shared port in Connection settings](.github/assets/screenshots/settings.png) |
| **Keyboard shortcuts** · `?` | **TTY mode** |
| ![Shortcut guide showing x to disconnect from any row](.github/assets/screenshots/shortcuts.png) | ![Node list and connection status in an ASCII terminal](.github/assets/screenshots/tty.png) |

### License

Copyright in the original code belongs to the JustRay authors and contributors. This modified version is distributed under the [GNU General Public License, version 3 only](LICENSE), without warranty. Third-party components retain their own licenses.

The daemon uses [Leadaxe/sing-box-lx](https://github.com/Leadaxe/sing-box-lx/tree/v1.14.9-lx.54), derived from [SagerNet/sing-box](https://github.com/SagerNet/sing-box). See the [engine's copyright and license notice](https://github.com/Leadaxe/sing-box-lx/blob/v1.14.9-lx.54/LICENSE). This fork is maintained independently of those projects.

For the source and build instructions matching a binary, open its [release](https://github.com/mohammadhejazirad/justray/releases), select **Source code** under **Assets** and use the included [build script](build.sh) or [GoReleaser configuration](.goreleaser.yaml). The pinned Go dependencies and replacements are listed in [go.mod](go.mod).
