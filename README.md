<p align="center">
  <img src=".github/assets/text.png" width="512" alt="JustRay">
</p>

<p align="center">
  <img alt="Platforms" src="https://img.shields.io/badge/platform-linux%20%7C%20macOS%20%7C%20windows-cba6f7?style=for-the-badge&logo=linux&logoColor=white&labelColor=1e1e2e">
</p>

<p align="center">
  A personal build of <a href="https://github.com/luynrs/justray/tree/00ffa0ab18d8cd9bc75cc5c00c7246be169a0add">JustRay</a> with dedicated connection keys and a compact terminal interface
</p>

<p align="center">
  <a href="README.md">English</a> / <a href=".github/docs/README.RU.md">Русский</a> / <a href=".github/docs/README.CN.md">简体中文</a> / <a href=".github/docs/README.FA.md">فارسی</a>
</p>

<p align="center">
  <img src=".github/assets/tui.gif" width="100%" alt="JustRay TUI">
</p>

### Features

- **Modern protocols:** VMess, VLESS (including XHTTP), Trojan, WireGuard/AmneziaWG, Shadowsocks, Hysteria 1/2, TUIC, AnyTLS, SOCKS5 and others
- **Flexible:** import subscriptions from raw links or Clash/Mihomo YAML, sing-box or Xray JSON with automatic refresh and a wide range of settings
- **Headless:** the daemon and embedded sing-box core run independently from the TUI, keeping connections alive after you detach
- **Lightweight:** 50 MB binary using about 50 MB of RAM
- **Rule-based routing:** rules for apps, domains, wildcard patterns and GeoIP/GeoSite
- **Cross-platform:** runs in modern terminals on Linux, macOS 13+, and Windows 1803+

### Try this checkout

Use Go 1.27.3 or newer. On Linux, run `sh scripts/demo.sh` to build both binaries and open a temporary profile with two example nodes. Press `↓`, `Enter`, `↓`, then `x` to try disconnecting from another row. The demo uses local proxy port 28080 and dummy SOCKS endpoints. It exercises the UI and daemon without providing internet access. Quitting the demo stops its daemon and removes its profile.

### Build Linux and Windows binaries

Run [build.sh](build.sh) with a POSIX shell from the repository root. You can build both targets on Linux. For Windows hosts, use Git Bash with Go installed or run the script in WSL.

| Command | Output |
| --- | --- |
| `sh build.sh` | Linux and Windows, both on amd64 |
| `sh build.sh linux` | `dist/linux-amd64/justray` and `justrayd` |
| `sh build.sh windows` | `dist/windows-amd64/justray.exe` and `justrayd.exe` |
| `sh build.sh linux arm64` | Linux for ARM64 |
| `sh build.sh --archive all all` | Both platforms for amd64 and arm64, including archives and checksums |

Keep both executables in the same directory. To use your regular profile, start `./dist/linux-amd64/justray` on Linux or `.\dist\windows-amd64\justray.exe` in Windows PowerShell. Substitute `arm64` for ARM machines.

The optional `--archive` flag needs `sha256sum`, plus `tar` and `gzip` for Linux packages or `zip` for Windows packages. Each archive under `dist/` includes the client, the daemon and the license. Verify generated archives with `(cd dist && sha256sum -c *.sha256)`. Run `sh build.sh --help` for all options.

See the [agent guide](AGENTS.md) for the code map and test commands.

### Upstream installation

These package managers and installers fetch the original project. Use the build commands above for this customized version.

Using package manager:

```bash
# macOS
brew install luynrs/tap/justray
```

```bash
# Arch Linux
yay -S justray-bin
```

```powershell
# Windows
winget install luynrs.justray
```

Alternatively, with [x-cmd](https://www.x-cmd.com/mod/eget):

```bash
x eget use luynrs/justray
```

Or via script:

```bash
# Linux / macOS
curl -fsSL https://raw.githubusercontent.com/luynrs/justray/main/install.sh | sh
```

```powershell
# Windows
irm https://raw.githubusercontent.com/luynrs/justray/main/install.ps1 | iex
```

Nix:

```bash
nix run github:luynrs/justray
```

```nix
# NixOS
# justray.url = "github:luynrs/justray"
{
  imports = [ inputs.justray.nixosModules.default ];
  programs.justray.enable = true;
}
```

```nix
# Home Manager
{
  imports = [ inputs.justray.homeManagerModules.default ];
  services.justray.enable = true;
}
```

### Usage

Run `justray`, press `a` to add a subscription or node, then select a node and press `Enter`. Pressing `Enter` on the active node keeps it connected. On a subscription header, it folds or expands the group.

Press **`x`** anywhere in the main list to disconnect, even if a filter hides the active node. While typing a filter, press `Enter` to apply it before using shortcuts. Use `c` to reconnect to the last node or `f` to find the active node. Finding the active node clears a filter only when it hides the node. Press `q` to leave the TUI with the daemon still running.

If you install JustRay via a package manager (except winget) or a script, you can also use the short alias `jray` for `justray`.

#### Connection

- `justray up [<node> | --regex <node>] [--tun | --proxy]`: start the daemon and connect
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
| `m`            | Switch mode (PROXY / TUN)   | `?`           | Show help              |
| `a`            | Add subscription / node     | `d`           | Delete subscription    |
| `o`            | Open settings               | `Tab`         | Switch settings tabs   |
| `Esc`          | Save settings / cancel edit | `q`, `Ctrl+C` | Exit TUI               |

### Upstream screenshots

| Main UI | Add modal |
|:---:|:---:|
| ![JustRay](.github/assets/screenshots/main.png) | ![JustRay (Add)](.github/assets/screenshots/add.png) |
| **TTY** | **Settings** |
| ![JustRay (TTY)](.github/assets/screenshots/tty.png) | ![JustRay (Settings)](.github/assets/screenshots/settings.png) |

### License
[GPL-3.0](LICENSE)
