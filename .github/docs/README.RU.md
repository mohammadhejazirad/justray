<p align="center">
  <img src="../assets/text.png" width="512" alt="JustRay">
</p>

<p align="center">
  <img alt="Платформы" src="https://img.shields.io/badge/platform-linux%20%7C%20macOS%20%7C%20windows-cba6f7?style=for-the-badge&logo=linux&logoColor=white&labelColor=1e1e2e">
</p>

<p align="center">
  Неофициальный форк терминального VPN-клиента <a href="https://github.com/luynrs/justray">luynrs/justray</a>
</p>

<p align="center">
  <a href="../../README.md">English</a> / <a href="README.RU.md">Русский</a> / <a href="README.CN.md">简体中文</a> / <a href="README.FA.md">فارسی</a>
</p>

16 декабря 2026 года [mohammadhejazirad](https://github.com/mohammadhejazirad) изменил код [исходного проекта на момент коммита `00ffa0a`](https://github.com/luynrs/justray/commit/00ffa0ab18d8cd9bc75cc5c00c7246be169a0add). В этой версии можно отключиться клавишей `x` из любой строки, выбрать System Proxy в верхней панели и изменить порт клавишей `p`. [Все изменения](../../README.md#origin-and-changes) · [GNU GPL v3](../../LICENSE)

<p align="center">
  <img src="../assets/tui.gif" width="100%" alt="JustRay v1.10.1 на примере тестовых нод. Подключение к Амстердаму, отключение из строки Лондона и повторное подключение">
</p>

### Возможности

- **Протоколы:** VMess, VLESS (включая XHTTP), Trojan, WireGuard/AmneziaWG, Shadowsocks, Hysteria 1/2, TUIC, AnyTLS, SOCKS5 и другие
- **Гибкий:** импорт подписок из ссылок, Clash/Mihomo YAML, sing-box или Xray JSON с автоматическим обновлением и широким выбором настроек
- **Автономный:** демон и встроенное ядро sing-box работают независимо от TUI, сохраняя подключение после закрытия интерфейса
- **Легковесный:** бинарь на 50 МБ, около 50 МБ RAM
- **Маршрутизация:** правила для приложений, доменов, wildcard-шаблонов и GeoIP/GeoSite
- **Кроссплатформенный:** работает в современных терминалах на Linux, macOS 13+ и Windows 1803+

### Установка и обновление

Для установки и обновления используйте одну и ту же команду. Скрипт загружает [последний стабильный выпуск этого репозитория](https://github.com/mohammadhejazirad/justray/releases/latest), проверяет SHA-256 и обновляет клиент и демон, сохраняя настройки и подписки.

**Linux / macOS**

```sh
curl -fsSL https://raw.githubusercontent.com/mohammadhejazirad/justray/main/install.sh | sh
```

**Windows PowerShell**

```powershell
irm https://raw.githubusercontent.com/mohammadhejazirad/justray/main/install.ps1 | iex
```

Если в `justray --help` есть команда `update`, можно проверить, установить и подтвердить версию следующими командами. Для перехода с 1.9.7 или 1.10.0 сначала запустите скрипт выше.

```sh
justray update --check
justray update
justray --version
```

![Проверка обновлений в Linux. Установленная и последняя версии совпадают — v1.10.1](../assets/screenshots/update.png)

### Использование

Запустите `justray`, нажмите `a`, чтобы добавить подписку или ноду, затем выберите ноду и нажмите `Enter`. Нажмите `x`, чтобы отключиться из любой строки списка. Нажмите `q`, чтобы выйти из TUI, сохранив подключение.

Скрипт также устанавливает короткую команду `jray`.

Нажимайте `m`, чтобы переключаться между Proxy, System Proxy и TUN. Клавиша `p` открывает редактор общего порта прокси. В примере порт меняется с `28080` на `28081`. По умолчанию используется `10808`.

![Переключение режимов и изменение порта в JustRay v1.10.1](../assets/modes.gif)

#### Подключение

- `justray up [<node> | --regex <node>] [--proxy | --system-proxy | --tun]`: запустить демон и подключиться
- `justray down`: отключиться
- `justray stop`: остановить демон
- `justray probe [sub | id | name]`: измерить пинг
- `justray status [--json]`: показать состояние подключения
- `justray logs [daemon | engine] [-f]`: просмотреть логи

#### Подписки и ноды

`justray subscription <command>` или `justray sub <command>`

- `add <url>`: добавить подписку или ссылку на ноду
- `remove <id | name>`: удалить подписку по ID или имени
- `refresh [id | name]`: обновить подписки
- `list [--json]`: вывести список подписок и нод

#### Дополнительно

- `-h`, `--help`: показать справку
- `-v`, `--version`: показать текущую версию

### Горячие клавиши

| **Кнопка** | **Действие** | **Кнопка** | **Действие** |
| ------------ | ------------ | ------------ | ------------ |
| `↑/↓`, `k/j`   | Навигация                  | `Shift+↑/↓`   | Изменить порядок подписок |
| `←/→`, `h/l`   | Свернуть / развернуть      | `Enter`       | Подключиться / сменить ноду |
| `x`            | Отключиться из любой строки | `c`          | Подключиться к последней ноде |
| `f`            | Найти активную ноду        | `Esc`         | Сбросить фильтр |
| `Home` / `End` | В начало / конец списка    | `/`           | Фильтровать ноды       |
| `t` / `T`      | Проверить задержку выбранной / всех нод | `r` / `R` | Обновить выбранную / все подписки |
| `m` / `M` | Следующий / предыдущий режим (Proxy, System Proxy, TUN) | `p` | Общий порт прокси (по умолчанию 10808) |
| `?` | Показать справку | | |
| `a`            | Добавить подписку / ноду   | `d`           | Удалить подписку       |
| `o`            | Открыть настройки          | `Tab`         | Переключить вкладку настроек |
| `Esc`          | Сохранить настройки / отменить ввод | `q`, `Ctrl+C` | Выйти из TUI   |

### Скриншоты v1.10.1

| Proxy | System Proxy |
|:---:|:---:|
| ![Активная нода и расход трафика](../assets/screenshots/main.png) | ![Системный прокси на порту 28081](../assets/screenshots/system.png) |
| **Добавить подписку** · `a` | **Изменить порт** · `p` |
| ![Ввод ссылки на подписку](../assets/screenshots/add.png) | ![Общий порт прокси](../assets/screenshots/settings.png) |
| **Горячие клавиши** · `?` | **Режим TTY** |
| ![Справка по клавишам](../assets/screenshots/shortcuts.png) | ![Список нод в режиме TTY](../assets/screenshots/tty.png) |

### Лицензия

[GPL-3.0](../../LICENSE)
