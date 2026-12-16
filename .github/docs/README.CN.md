<p align="center">
  <img src="../assets/text.png" width="512" alt="JustRay">
</p>

<p align="center">
  <img alt="支持的平台" src="https://img.shields.io/badge/platform-linux%20%7C%20macOS%20%7C%20windows-cba6f7?style=for-the-badge&logo=linux&logoColor=white&labelColor=1e1e2e">
</p>

<p align="center">
  终端 VPN 客户端 <a href="https://github.com/luynrs/justray">luynrs/justray</a> 的非官方分支
</p>

<p align="center">
  <a href="../../README.md">English</a> / <a href="README.RU.md">Русский</a> / <a href="README.CN.md">简体中文</a> / <a href="README.FA.md">فارسی</a>
</p>

2026 年 12 月 16 日，[mohammadhejazirad](https://github.com/mohammadhejazirad) 在[原项目提交 `00ffa0a`](https://github.com/luynrs/justray/commit/00ffa0ab18d8cd9bc75cc5c00c7246be169a0add) 的基础上进行了修改。本版本支持在任意行按 `x` 断开连接，从顶部栏选择 System Proxy，按 `p` 编辑代理端口。[查看改动](../../README.md#origin-and-changes) · [GNU GPL v3](../../LICENSE)

<p align="center">
  <img src="../assets/tui.gif" width="100%" alt="JustRay TUI">
</p>

### 功能

- **协议支持：** VMess、VLESS（含 XHTTP）、Trojan、WireGuard/AmneziaWG、Shadowsocks、Hysteria 1/2、TUIC、AnyTLS、SOCKS5 等
- **导入与设置：** 可导入节点链接，以及 Clash/Mihomo YAML、sing-box 或 Xray JSON 格式的订阅，支持自动更新和多种设置
- **后台运行：** 后台服务和内嵌的 sing-box 核心独立于 TUI 运行，关闭界面后仍保持连接
- **轻量：** 二进制文件 50 MB，内存占用约 50 MB
- **基于规则的路由：** 支持应用、域名、通配符和 GeoIP/GeoSite 规则
- **平台支持：** 可在 Linux、macOS 13+ 和 Windows 1803+ 的现代终端中运行

### 安装

[下载此版本](https://github.com/mohammadhejazirad/justray/releases/latest)。下列安装命令会安装上游版本。

使用包管理器：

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

也可以使用 [x-cmd](https://www.x-cmd.com/mod/eget)：

```bash
x eget use luynrs/justray
```

或通过脚本安装：

```bash
# Linux / macOS
curl -fsSL https://raw.githubusercontent.com/luynrs/justray/main/install.sh | sh
```

```powershell
# Windows
irm https://raw.githubusercontent.com/luynrs/justray/main/install.ps1 | iex
```

Nix：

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

### 使用

运行 `justray`，按 `a` 添加订阅或节点，然后选中节点并按 `Enter` 连接。在列表任意位置按 `x` 断开连接。按 `q` 退出 TUI 并保持连接。

通过包管理器（winget 除外）或脚本安装后，也可以用 `jray` 代替 `justray`。

#### 连接

- `justray up [<node> | --regex <node>] [--proxy | --system-proxy | --tun]`：启动后台服务并连接
- `justray down`：断开连接
- `justray stop`：停止后台服务
- `justray probe [sub | id | name]`：测量节点延迟
- `justray status [--json]`：查看连接状态
- `justray logs [daemon | engine] [-f]`：查看日志

#### 订阅与节点

`justray subscription <command>` 或 `justray sub <command>`

- `add <url>`：添加订阅或节点链接
- `remove <id | name>`：按 ID 或名称删除订阅
- `refresh [id | name]`：更新订阅
- `list [--json]`：列出订阅和节点

#### 其他选项

- `-h`、`--help`：显示帮助
- `-v`、`--version`：显示当前版本

### 快捷键

| **按键** | **操作** | **按键** | **操作** |
| ------------ | ------------ | ------------ | ------------ |
| `↑/↓`、`k/j`   | 移动光标                   | `Shift+↑/↓`   | 调整订阅顺序           |
| `←/→`、`h/l`   | 折叠 / 展开                | `Enter`       | 连接 / 切换节点        |
| `x`            | 在列表任意位置断开连接      | `c`           | 重新连接上次的节点      |
| `f`            | 定位当前连接的节点          | `Esc`         | 清除筛选               |
| `Home` / `End` | 跳转到顶部 / 底部          | `/`           | 筛选节点               |
| `t` / `T`      | 测量选中节点 / 所有节点的延迟 | `r` / `R`     | 更新选中订阅 / 所有订阅 |
| `m` / `M` | 切换到下一个 / 上一个模式（Proxy、System Proxy、TUN） | `p` | 编辑共用代理端口（默认 10808） |
| `?` | 显示帮助 | | |
| `a`            | 添加订阅 / 节点            | `d`           | 删除订阅               |
| `o`            | 打开设置                   | `Tab`         | 切换设置标签页         |
| `Esc`          | 保存设置 / 取消编辑        | `q`、`Ctrl+C` | 退出 TUI               |

### 截图

| 主界面 | 添加弹窗 |
|:---:|:---:|
| ![JustRay](../assets/screenshots/main.png) | ![JustRay (Add)](../assets/screenshots/add.png) |
| **TTY** | **设置** |
| ![JustRay (TTY)](../assets/screenshots/tty.png) | ![JustRay (Settings)](../assets/screenshots/settings.png) |

### 许可证

[GPL-3.0](../../LICENSE)
