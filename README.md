<p align="center">
  <img src="asset/LOGO-BAR.png" alt="ClashWerge banner — terminal-first Mihomo manager for Linux" width="880" />
</p>

<h1 align="center">ClashWerge</h1>

<p align="center">
  <strong>Terminal-first, user-mode Mihomo manager for Linux (TUI · CLI)</strong>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&amp;logoColor=white" alt="Go 1.27" />
  <img src="https://img.shields.io/badge/Linux-Debian%20%2F%20Ubuntu-334155?logo=linux&amp;logoColor=white" alt="Linux Debian and Ubuntu" />
  <img src="https://img.shields.io/badge/Arch-AMD64%20%7C%20ARM64-2563EB" alt="AMD64 and ARM64" />
  <img src="https://img.shields.io/github/v/release/XLYing23333/ClashWerge?color=16A34A" alt="Latest Release" />
  <img src="https://img.shields.io/badge/License-GPL--3.0-F59E0B" alt="GPL-3.0 License" />
</p>

<p align="center">
  <strong>English</strong> · <a href="README-CN.md">简体中文</a> · <a href="https://github.com/XLYing23333/ClashWerge/releases">Releases</a> · <a href="docs/RELEASING.md">Releasing</a>
</p>

---

**ClashWerge** (`clashwerge`) is a standalone Go manager for [Mihomo](https://github.com/MetaCubeX/mihomo) on Linux, built for both personal workstations and shared compute / GPU servers accessed over Remote SSH. It ships with a bundled Mihomo core and GeoData (`geoip.metadb`, `geosite.dat`), requiring no external language runtime.

In its default **Portable User Mode**, `clashwerge` runs entirely as an unprivileged user without `sudo` or global installation, automatically avoids multi-user port conflicts, syncs `direct.txt` into `NO_PROXY` and Fake-IP exclusions, and renders a full-screen bilingual (`EN / 中文`) Atom One Dark TUI tuned for both TrueColor and 256-color SSH terminals. Privileged **TUN mode** and system-wide `systemd` autostart remain available when explicitly invoked with `sudo`.

<p align="center">
  <a href="https://raw.githubusercontent.com/XLYing23333/ClashWerge/main/assets/ClashWerge-v1.0.0-Promo-1080p.mp4">
    <img src="assets/ClashWerge-v1.0.0-Cover.png" alt="Watch the ClashWerge v1.0.0 demo · 30 seconds · 1080p" width="880" />
  </a>
  <br />
  <a href="https://raw.githubusercontent.com/XLYing23333/ClashWerge/main/assets/ClashWerge-v1.0.0-Promo-1080p.mp4"><strong>▶ Watch the ClashWerge v1.0.0 demo · 30 seconds · 1080p</strong></a>
</p>

## Quick Start for Agents

Copy and paste the prompt below directly to your AI agent (Codex, Claude Code, Antigravity, Cursor, etc.) to install, configure, and verify ClashWerge step by step without `sudo`:

```text
Deploy and verify ClashWerge v1.0.0 in non-root Portable User Mode (never use sudo or mode tun unless explicitly requested):
1. Download https://github.com/XLYing23333/ClashWerge/releases/download/v1.0.0/clashwerge_1.0.0_linux_amd64.tar.gz (or arm64 on ARM servers) into ~/software/ using wget and extract it (extracts into ~/software/ClashWerge).
2. cd ~/software/ClashWerge && ./clashwerge init — this installs the user-level ~/.local/bin/clashwerge symlink, applies default LAN+CN DIRECT and AI PROXY presets, and idempotently updates ~/.bashrc (plus ~/.zshrc and ~/.zshenv when Zsh is present) so both interactive terminals and Remote SSH / Codex Desktop automatically load ~/.clashwerge/config/proxy.env.
3. Ask the user for their subscription URL (or use the one provided), then run:
   clashwerge subscriptions add "<NAME>" "<SUBSCRIPTION_URL>"
   clashwerge subscriptions activate "<NAME>"
4. If the user specifies custom direct domains (e.g. internal services), add each with `clashwerge direct add <DOMAIN>`.
5. Start the user-mode core (`clashwerge start`), select a fast working node (`clashwerge nodes test-all` and `clashwerge nodes select <GROUP> <NODE>`), and verify:
   - `clashwerge status` reports `"active": true`
   - `~/.clashwerge/config/proxy.env` exists (HTTP/HTTPS proxy only, no socks5 ALL_PROXY)
   - `clashwerge check-ai` passes OpenAI / Codex / Anthropic / Antigravity / GitHub / YouTube checks
   - Test direct-rule bypass if custom direct domains were added.
6. Keep all changes strictly inside ~/software/ClashWerge, ~/.clashwerge, ~/.local/bin/clashwerge, and the marked ClashWerge blocks in the user's shell rc files.
```

## Quick Start

### Requirements

- Linux (`amd64` or `arm64`), tested on Debian 12+ and Ubuntu 22.04+
- No `sudo` or Python/Node.js runtime required for Portable User Mode (`system` proxy)
- `sudo` and `/dev/net/tun` required only when explicitly enabling `mode tun` or system-wide `autostart`

### Portable User Mode (Recommended)

```bash
# 1. Download & extract
ARCH=$(uname -m | sed 's/x86_64/amd64/; s/aarch64/arm64/')
wget -O "clashwerge_1.0.0_linux_${ARCH}.tar.gz" \
  "https://github.com/XLYing23333/ClashWerge/releases/download/v1.0.0/clashwerge_1.0.0_linux_${ARCH}.tar.gz"
tar -xzf "clashwerge_1.0.0_linux_${ARCH}.tar.gz" && cd ClashWerge

# 2. Initialize & reload shell
./clashwerge init
[ -n "${ZSH_VERSION:-}" ] && source ~/.zshrc || source ~/.bashrc

# 3. Optional CLI subscription
# clashwerge subscriptions add 'MySub' 'https://provider.example/subscription'
# clashwerge subscriptions activate 'MySub'

# 4. Launch TUI
clashwerge
```

> [!TIP]
> `clashwerge init` links `~/.local/bin/clashwerge` (plus a `clashtx` convenience alias), applies default LAN+CN direct and AI proxy rules, and writes proxy loading into `~/.zshenv` / `~/.bashrc` (HTTP/HTTPS only, `unset all_proxy ALL_PROXY`) so both interactive shells and Remote SSH / Codex Desktop work out of the box. Run `clashwerge init --uninstall` to remove.

<details>
<summary><strong>Debian / Ubuntu <code>.deb</code> Installation (Optional)</strong></summary>

```bash
ARCH=$(uname -m | sed 's/x86_64/amd64/; s/aarch64/arm64/')
wget -O "clashwerge_1.0.0_${ARCH}.deb" \
  "https://github.com/XLYing23333/ClashWerge/releases/download/v1.0.0/clashwerge_1.0.0_${ARCH}.deb"
sudo apt install "./clashwerge_1.0.0_${ARCH}.deb"

# Or one-line installer for the latest .deb release:
bash -c 'set -o pipefail; curl -fsSL https://raw.githubusercontent.com/XLYing23333/ClashWerge/main/scripts/install.sh | bash'
```

After installing `.deb`, daily `system` mode still runs without `sudo` (`clashwerge init`, `clashwerge start`, `clashwerge`). Use `sudo clashwerge mode tun` or `sudo clashwerge autostart enable` only when privileged TUN or system `systemd` units are needed.

</details>

## Preview

<table>
  <tr>
    <td width="50%"><img src="asset/Terminal1.jpg" alt="ClashWerge Dashboard with live traffic monitor and common connectivity check" /><br /><sub><b>Dashboard</b> — live traffic, core control, and 6-target connectivity check</sub></td>
    <td width="50%"><img src="asset/Terminal2.jpg" alt="ClashWerge Proxy tab with user-mode system proxy and optional sudo TUN" /><br /><sub><b>Proxy</b> — user-mode system proxy settings and optional TUN</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="asset/Terminal3.jpg" alt="ClashWerge Nodes tab with inline group, mode, and latency sort controls" /><br /><sub><b>Nodes</b> — inline group/mode switching and latency testing</sub></td>
    <td width="50%"><img src="asset/Terminal4.jpg" alt="ClashWerge Rules tab managing direct.txt and proxy.txt entries" /><br /><sub><b>Rules</b> — hot-reloaded <code>direct.txt</code> and <code>proxy.txt</code> presets</sub></td>
  </tr>
</table>

## Features

### User-Mode Portable Runtime & Optional TUN

- **Zero-`sudo` daily operation**: `init`, `start`, `stop`, `restart`, `subscriptions`, `nodes`, `direct`, `proxy`, `core update`, and the TUI all run under the current user UID and store private `0700` data in `~/.clashwerge/` (or `--home /path`).
- **One-command user initialization (`clashwerge init`)**: Links `~/.local/bin/clashwerge`, applies default LAN+CN direct and AI proxy rules, and idempotently writes/updates shell integration blocks in `~/.bashrc`, `~/.zshrc`, and `~/.zshenv` with `clashwerge-on` / `clashwerge-off` toggles.
- **Multi-user port isolation**: On first initialization, `clashwerge` probes `127.0.0.1:7897` and `127.0.0.1:19090` and automatically increments to the next free loopback port if already occupied by another user on the same server.
- **Optional TUN & systemd**: TUN mode (`sudo clashwerge mode tun`) and system-wide `systemd` units (`sudo clashwerge autostart enable`) remain supported when run with `sudo`.

### Atom One Dark Bilingual TUI (`EN / 中文`)

- Built with `bubbletea/v2` and `lipgloss/v2` using XTGETTCAP TrueColor negotiation (`RGB`/`Tc`) with explicit neutral-gray `ANSI256` and native `ANSI16` fallbacks, emitting explicit opaque backgrounds so colors stay consistent across Linux, macOS, Windows, SSH, `tmux`, and wallpaper/transparent terminals.
- **Responsive live traffic monitor**: The Dashboard traffic panel automatically scales both horizontally (up to 256 live samples) and vertically with terminal window size — expanding into dual multi-row sub-pixel area graphs with live rate, peak readout, and Y-axis ticks on tall terminals, and gracefully compacting on small windows.
- **5 interactive tabs** (`1`–`5` or mouse click): `Dashboard`, `Proxy`, `Subscriptions`, `Nodes`, and `Rules`, with inline clickable group chips, inline routing-mode switcher, and one-click sort cycling directly on the Nodes page (no secondary selection pages).
- **One-click language switching**: Click **`en/文`** on Dashboard or press **`L`** from any tab to switch between English and Simplified Chinese (persisted in `config.json`).

### Rule-Mode Routing (`direct.txt` & `proxy.txt`) & Diagnostics

- **`~/.clashwerge/config/direct.txt`** (LAN + CN preset applied by default via `clashwerge init`): applied ahead of subscription rules in `rule` mode, excluded from Fake-IP DNS, hot-reloaded within ~2 seconds on edit, and automatically synced into `proxy.env` `NO_PROXY`:
  ```text
  example.com         # DOMAIN-SUFFIX,example.com,DIRECT
  =exact.example.com  # DOMAIN,exact.example.com,DIRECT
  ~tsinghua           # DOMAIN-KEYWORD,tsinghua,DIRECT
  10.0.0.0/8          # IP-CIDR,10.0.0.0/8,DIRECT,no-resolve
  @geoip:private      # GEOIP,private,DIRECT,no-resolve
  @geosite:cn         # GEOSITE,cn,DIRECT (uses bundled geosite.dat)
  @geoip:cn           # GEOIP,cn,DIRECT,no-resolve (uses bundled geoip.metadb)
  ```
- **`~/.clashwerge/config/proxy.txt`** (AI preset applied by default via `clashwerge init`): routes OpenAI, ChatGPT/Codex, Anthropic, Gemini, GitHub, and HuggingFace through the active primary proxy group ahead of subscription rules.
- **Automatic info-node filtering**: Informational pseudo-nodes (e.g., quota/expiry notices) are automatically stripped from `url-test`, `fallback`, and `load-balance` groups when generating `mihomo.yaml`.
- **Common connectivity probe**: `clashwerge check-ai` (or Dashboard `Connectivity` / `i`) concurrently tests `OpenAI`, `Codex`, `Anthropic`, `Antigravity`, `GitHub`, and `YouTube` in a 2-column layout through the active proxy.
- **Safe Mihomo core updates**: `clashwerge core check-update` and `clashwerge core update` verify official SHA256 digests and keep a rollback copy (`~/.clashwerge/data/cores/` in user mode; `/var/lib/clashwerge/cores/` when run as root).
- **Custom JavaScript hook**: Optional `~/.clashwerge/config/global_script.js` defining `main(config)` runs in a sandboxed `goja` VM with a 2-second timeout (see [examples/global_script.js](examples/global_script.js)).

### Common CLI Commands

| Command | Description |
| :--- | :--- |
| `clashwerge` | Launch the TUI |
| `clashwerge init [--uninstall]` | Install `clashwerge` (+ `clashtx` alias), shell rc, and default CN+AI rules |
| `clashwerge start \| stop \| restart \| status` | Manage the Mihomo daemon |
| `clashwerge direct add\|remove <ENTRY>` | Manage `direct.txt` rules |
| `clashwerge proxy add\|remove <ENTRY>` | Manage `proxy.txt` rules |
| `clashwerge check-ai` | Probe OpenAI, Codex, Anthropic, Antigravity, GitHub, and YouTube |
| `clashwerge help` | Show all commands and sub-options |

## Development and Deployment

Building from source requires Go 1.27, Bash, `curl`, `gzip`, `tar`, and `dpkg-deb` (for `.deb` packaging). Note that `vendor/` holds bundled runtime geodata rather than Go modules, so set `GOFLAGS=-mod=readonly`.

```bash
export GOFLAGS=-mod=readonly
go test -race ./internal/... ./cmd/...
go vet ./internal/... ./cmd/...

# Build portable tarballs (amd64 / arm64, extracts as ClashWerge/)
bash scripts/go/build-portable.sh amd64
bash scripts/go/build-portable.sh arm64

# Build Debian packages (amd64 / arm64)
bash scripts/go/build-deb.sh amd64
bash scripts/go/build-deb.sh arm64
```

See [docs/RELEASING.md](docs/RELEASING.md) for the full release export and checksum verification workflow.

### Data Layout

```text
~/.clashwerge/
├── config/
│   ├── config.json          # Settings, selected nodes, language preference
│   ├── subscriptions/       # Stored subscription YAML files
│   ├── direct.txt           # Global DIRECT rules (also synced to NO_PROXY & Fake-IP)
│   ├── proxy.txt            # Forced PROXY rules for rule mode
│   ├── global_script.js     # Optional Goja JS transform
│   ├── mihomo.yaml          # Generated runtime config
│   └── proxy.env            # Shell proxy environment variables (HTTP/HTTPS + NO_PROXY)
├── data/
│   └── cores/               # User-mode updated Mihomo binaries (with rollback copy)
└── cache/
    ├── mihomo.pid           # Verified process identity record
    └── logs/                # Bounded Mihomo logs (up to 4 x 20 MiB)
```

## Acknowledgements

- [Mihomo (MetaCubeX)](https://github.com/MetaCubeX/mihomo) — Proxy core
- [Clash Verge Rev](https://github.com/clash-verge-rev/clash-verge-rev) — Design and workflow reference
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — Terminal application framework
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) — Terminal styling and layout
- [Bubbles](https://github.com/charmbracelet/bubbles) — TUI components
- [goja](https://github.com/dop251/goja) — Embedded JavaScript runtime for `global_script.js`

## License

Licensed under the [GNU General Public License v3.0](LICENSE). Bundled core and dependencies follow their respective licenses.
