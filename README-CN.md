<p align="center">
  <img src="asset/LOGO-BAR.png" alt="ClashWerge 横幅 — Linux 终端优先的 Mihomo 管理工具" width="880" />
</p>

<h1 align="center">ClashWerge</h1>

<p align="center">
  <strong>Linux 终端优先的用户态 Mihomo 管理工具（TUI · CLI）</strong>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&amp;logoColor=white" alt="Go 1.27" />
  <img src="https://img.shields.io/badge/Linux-Debian%20%2F%20Ubuntu-334155?logo=linux&amp;logoColor=white" alt="Linux Debian 与 Ubuntu" />
  <img src="https://img.shields.io/badge/Arch-AMD64%20%7C%20ARM64-2563EB" alt="AMD64 与 ARM64" />
  <img src="https://img.shields.io/github/v/release/XLYing23333/ClashWerge?color=16A34A" alt="最新正式版" />
  <img src="https://img.shields.io/badge/License-GPL--3.0-F59E0B" alt="GPL-3.0 许可证" />
</p>

<p align="center">
  <a href="README.md">English</a> · <strong>简体中文</strong> · <a href="https://github.com/XLYing23333/ClashWerge/releases">Releases</a> · <a href="docs/RELEASING.md">发布说明</a>
</p>

---

**ClashWerge**（简称 `clashwerge`）是一款基于 Go 编写的 Linux [Mihomo](https://github.com/MetaCubeX/mihomo) 独立管理工具，专为个人工作站与 Remote SSH 下的多用户算力 / GPU 服务器设计。安装包内置 Mihomo 核心与 GeoData（`geoip.metadb`、`geosite.dat`），无需任何 Python 或 Node.js 运行时。

在默认的 **Portable 用户态模式**下，`clashwerge` 全程以普通用户运行、无需 `sudo` 与全局安装，首次启动自动避让同机已占用的本地端口，支持将 `direct.txt` 自动同步到 `NO_PROXY` 与 Fake-IP 排除列表，并提供全屏中英双语（`en/文`）Atom One Dark 终端界面（针对真彩与 SSH 256 色终端均已校准，无蓝底与透明漏底）。需要全局接管路由或系统级开机自启时，仍可通过 `sudo` 按需启用 **TUN 模式**与 `systemd` 服务。

<p align="center">
  <a href="https://raw.githubusercontent.com/XLYing23333/ClashWerge/main/assets/ClashWerge-v1.0.0-Promo-1080p.mp4">
    <img src="assets/ClashWerge-v1.0.0-Cover.png" alt="观看 ClashWerge v1.0.0 操作演示 · 30 秒 · 1080p" width="880" />
  </a>
  <br />
  <a href="https://raw.githubusercontent.com/XLYing23333/ClashWerge/main/assets/ClashWerge-v1.0.0-Promo-1080p.mp4"><strong>▶ 观看 ClashWerge v1.0.0 操作演示 · 30 秒 · 1080p</strong></a>
</p>

## Agent 一键部署提示词

可直接复制下方提示词发给你的 AI Agent（Codex、Claude Code、Antigravity、Cursor 等），让其以非 root 方式逐步完成下载、初始化、订阅配置与连通性验收：

```text
请以非 root Portable 用户态部署并验证 ClashWerge v1.0.0（除非我明确要求，否则不要使用 sudo 或 mode tun）：
1. 使用 wget 下载 https://github.com/XLYing23333/ClashWerge/releases/download/v1.0.0/clashwerge_1.0.0_linux_amd64.tar.gz（ARM 服务器改用 linux_arm64）到 ~/software/ 并解压（解压目录为 ~/software/ClashWerge）。
2. 进入 ~/software/ClashWerge 执行 ./clashwerge init：自动创建用户级软链 ~/.local/bin/clashwerge、启用默认内网+国内直连与 AI 强制代理预设，并幂等覆盖更新 ~/.bashrc（若存在 Zsh 则同步更新 ~/.zshrc 与 ~/.zshenv，确保交互终端与 Remote SSH / Codex Desktop 自动加载 ~/.clashwerge/config/proxy.env）。
3. 询问或使用我提供的订阅链接，执行：
   clashwerge subscriptions add "<名称>" "<订阅URL>"
   clashwerge subscriptions activate "<名称>"
4. 如我指定了内网/自有域名直连，逐条执行 `clashwerge direct add <域名>`。
5. 启动用户态核心（`clashwerge start`），测速并切换到低延迟可用节点（`clashwerge nodes test-all` 与 `clashwerge nodes select <分组> <节点>`），然后逐步验收：
   - `clashwerge status` 返回 `"active": true`
   - `~/.clashwerge/config/proxy.env` 已生成（仅导出 HTTP/HTTPS 代理，不包含 socks5 ALL_PROXY）
   - `clashwerge check-ai` 通过 OpenAI / Codex / Anthropic / Antigravity / GitHub / YouTube 连通性检测
   - 如配置了自定义直连域名，顺带验证其走直连。
6. 所有修改仅限于 ~/software/ClashWerge、~/.clashwerge、~/.local/bin/clashwerge 以及 shell 配置文件中的 ClashWerge 标记块。
```

## 快速开始

### 环境要求

- Linux（`amd64` 或 `arm64`），支持 Debian 12+、Ubuntu 22.04+
- Portable 用户态代理模式（`system`）**无需 `sudo`**，无需任何额外语言运行时
- 仅当显式启用 `mode tun` 或系统级 `autostart` 时需要 `sudo` 与 `/dev/net/tun`

### Portable 用户态模式（推荐）

```bash
# 1. 自动识别架构并下载解压
ARCH=$(uname -m | sed 's/x86_64/amd64/; s/aarch64/arm64/')
wget -O "clashwerge_1.0.0_linux_${ARCH}.tar.gz" \
  "https://github.com/XLYing23333/ClashWerge/releases/download/v1.0.0/clashwerge_1.0.0_linux_${ARCH}.tar.gz"
tar -xzf "clashwerge_1.0.0_linux_${ARCH}.tar.gz" && cd ClashWerge

# 2. 初始化并重载当前 Shell
./clashwerge init
[ -n "${ZSH_VERSION:-}" ] && source ~/.zshrc || source ~/.bashrc

# 3. 可选：命令行添加订阅
# clashwerge subscriptions add '我的订阅' 'https://provider.example/subscription'
# clashwerge subscriptions activate '我的订阅'

# 4. 启动 TUI
clashwerge
```

> [!TIP]
> `clashwerge init` 会自动创建 `~/.local/bin/clashwerge`（并附带 `clashtx` 兼容软链）、开启默认内网+国内直连与 AI 代理规则，并将代理配置写入 `~/.zshenv` / `~/.bashrc`（仅 HTTP/HTTPS，`unset all_proxy ALL_PROXY`），交互终端与 Remote SSH / Codex Desktop 开箱即用；卸载运行 `clashwerge init --uninstall`。

<details>
<summary><strong>Debian / Ubuntu <code>.deb</code> 安装（可选）</strong></summary>

```bash
ARCH=$(uname -m | sed 's/x86_64/amd64/; s/aarch64/arm64/')
wget -O "clashwerge_1.0.0_${ARCH}.deb" \
  "https://github.com/XLYing23333/ClashWerge/releases/download/v1.0.0/clashwerge_1.0.0_${ARCH}.deb"
sudo apt install "./clashwerge_1.0.0_${ARCH}.deb"

# 或使用一键脚本安装最新 .deb 发布版：
bash -c 'set -o pipefail; curl -fsSL https://raw.githubusercontent.com/XLYing23333/ClashWerge/main/scripts/install.sh | bash'
```

安装 `.deb` 后，日常 `system` 模式依然可以免 `sudo` 直接运行（`clashwerge init`、`clashwerge start`、`clashwerge`）；仅在需要 TUN 虚拟网卡或系统级开机自启时使用 `sudo clashwerge mode tun` / `sudo clashwerge autostart enable`。

</details>

## 界面预览

<table>
  <tr>
    <td width="50%"><img src="asset/Terminal1.jpg" alt="ClashWerge 仪表盘：实时流量监控与常用连通性诊断" /><br /><sub><b>仪表盘</b> — 实时流量、内核控制与 6 项常用连通性诊断</sub></td>
    <td width="50%"><img src="asset/Terminal2.jpg" alt="ClashWerge 代理页：用户态系统代理与可选 sudo TUN" /><br /><sub><b>代理</b> — 用户态系统代理设置与按需 TUN 开关</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="asset/Terminal3.jpg" alt="ClashWerge 节点页：内联代理组、模式与延迟排序切换" /><br /><sub><b>节点</b> — 内联代理组/模式切换与延迟测速</sub></td>
    <td width="50%"><img src="asset/Terminal4.jpg" alt="ClashWerge 规则页：管理 direct.txt 与 proxy.txt" /><br /><sub><b>规则</b> — 热重载 <code>direct.txt</code> 与 <code>proxy.txt</code> 规则预设</sub></td>
  </tr>
</table>

## 项目功能

### 用户态 Portable 运行与按需 TUN

- **日常零 `sudo`**：`init`、`start`、`stop`、`restart`、`subscriptions`、`nodes`、`direct`、`proxy`、`core update` 与 TUI 全部以当前普通用户身份运行，私有数据（权限 `0700`）隔离保存在 `~/.clashwerge/`（可通过 `--home` 指定独立目录）。
- **一键用户级初始化（`clashwerge init`）**：自动创建 `~/.local/bin/clashwerge` 软链、导入默认内网+国内直连与 AI 代理规则，并以标记块幂等更新 `~/.bashrc` / `~/.zshrc` / `~/.zshenv`（附带 `clashwerge-on` / `clashwerge-off` 快捷开关）。
- **多用户端口防冲突**：首次初始化自动探测 `127.0.0.1:7897` 与 `127.0.0.1:19090`，若被同机其他用户占用则自动顺延分配空闲端口，不互相抢占。
- **保留特权 TUN 与 systemd**：按需使用 `sudo clashwerge mode tun` 开启全局 TUN，或通过 `sudo clashwerge autostart enable` 配置系统级开机自启。

### Atom One Dark 中英双语 TUI（`en/文`）

- 基于 `bubbletea/v2` 与 `lipgloss/v2` 构建，启用 `XTGETTCAP` 真彩色自动协商（`RGB`/`Tc`）与显式中性灰 `ANSI256` / 原生 `ANSI16` 回退，并输出显式不透明背景，在 Linux / macOS / Windows / SSH / `tmux` 以及带壁纸/透明终端下均保持一致且不漏底。
- **自适应实时流量监控**：仪表盘流量卡片随终端窗口宽高自动伸缩（横向支持最长 256 点历史采样，纵向在大屏终端自动扩展为上下双面板多行平滑面积图 + 实时/峰值速率 + Y 轴刻度，小屏终端自动折叠保持零溢出）。
- **5 个交互标签页**（数字键 `1`–`5` 或鼠标点击）：`仪表盘`、`代理`、`订阅`、`节点`、`规则`；节点页支持**内联点击/快捷键即时切换代理组、路由模式与排序**，无需进入二级选择页面，列表高度随终端高度动态铺满。
- **一键中英文切换**：点击仪表盘上的 **`en/文`** 按钮或在任意页面按 **`L`** 即时切换简体中文 / English，并持久化保存到 `config.json`。

### 规则模式直连 / 强制代理（`direct.txt` & `proxy.txt`）与诊断

- **`~/.clashwerge/config/direct.txt`**（执行 `clashwerge init` 时默认开启内网 + 国内直连预设）：在 `rule` 模式下优先于订阅规则生效，自动加入 Fake-IP 排除，编辑保存约 2 秒内热重载，并将域名/IP/CIDR 自动同步到 `proxy.env` 的 `NO_PROXY`：
  ```text
  example.com         # DOMAIN-SUFFIX,example.com,DIRECT
  =exact.example.com  # DOMAIN,exact.example.com,DIRECT
  ~tsinghua           # DOMAIN-KEYWORD,tsinghua,DIRECT
  10.0.0.0/8          # IP-CIDR,10.0.0.0/8,DIRECT,no-resolve
  @geoip:private      # GEOIP,private,DIRECT,no-resolve
  @geosite:cn         # GEOSITE,cn,DIRECT（复用内置 geosite.dat）
  @geoip:cn           # GEOIP,cn,DIRECT,no-resolve（复用内置 geoip.metadb）
  ```
- **`~/.clashwerge/config/proxy.txt`**（执行 `clashwerge init` 时默认开启 AI 预设）：在 `rule` 模式下置于 `direct.txt` 之后、订阅规则之前，将 OpenAI、ChatGPT/Codex、Anthropic、Gemini、GitHub 与 HuggingFace 强制路由到主代理组。
- **机场信息伪节点自动过滤**：生成 `mihomo.yaml` 时自动从 `url-test`、`fallback`、`load-balance` 组剔除流量/到期提示等伪节点，避免自动故障转移选空。
- **常用连通性诊断**：`clashwerge check-ai`（或在仪表盘点击 `常用连通性诊断` / 按 `i`）并发探测 `OpenAI`、`Codex`、`Anthropic`、`Antigravity`、`GitHub` 与 `YouTube`（宽屏自动两列展示）。
- **Mihomo 内核校验更新**：`clashwerge core check-update` 与 `clashwerge core update` 从官方稳定版下载并校验 SHA256，保留回滚副本（用户态存于 `~/.clashwerge/data/cores/`，root 存于 `/var/lib/clashwerge/cores/`）。
- **自定义配置脚本**：支持在 `~/.clashwerge/config/global_script.js` 中定义 `main(config)`（通过 `goja` 沙箱执行，2 秒超时，参见 [examples/global_script.js](examples/global_script.js)）。

### 常用 CLI 命令

| 命令 | 说明 |
| :--- | :--- |
| `clashwerge` | 启动 TUI |
| `clashwerge init [--uninstall]` | 安装 `clashwerge`（含 `clashtx` 别名）、shell 配置与默认 CN+AI 规则 |
| `clashwerge start \| stop \| restart \| status` | 启停与查看 Mihomo 状态 |
| `clashwerge direct add\|remove <规则>` | 管理 `direct.txt` 直连规则 |
| `clashwerge proxy add\|remove <规则>` | 管理 `proxy.txt` 强制代理规则 |
| `clashwerge check-ai` | 探测 OpenAI、Codex、Anthropic、Antigravity、GitHub 与 YouTube |
| `clashwerge help` | 查看完整命令与参数 |

## 开发与构建

从源码构建需要 Go 1.27、Bash、`curl`、`gzip`、`tar` 与 `dpkg-deb`（构建 `.deb` 时需要）。由于 `vendor/` 目录用于存放内置 GeoData 而非 Go 依赖，构建与测试时请设置 `GOFLAGS=-mod=readonly`。

```bash
export GOFLAGS=-mod=readonly
go test -race ./internal/... ./cmd/...
go vet ./internal/... ./cmd/...

# 构建 Portable 便携包（amd64 / arm64，解压目录为 ClashWerge/）
bash scripts/go/build-portable.sh amd64
bash scripts/go/build-portable.sh arm64

# 构建 Debian 安装包（amd64 / arm64）
bash scripts/go/build-deb.sh amd64
bash scripts/go/build-deb.sh arm64
```

完整发布与校验流程参见 [docs/RELEASING.md](docs/RELEASING.md)。

### 数据目录结构

```text
~/.clashwerge/
├── config/
│   ├── config.json          # 运行配置、已选节点与界面语言
│   ├── subscriptions/       # 原始订阅 YAML 文件
│   ├── direct.txt           # 全局直连清单（同步 Fake-IP 排除与 NO_PROXY）
│   ├── proxy.txt            # 规则模式强制代理清单
│   ├── global_script.js     # 可选 JS 配置脚本
│   ├── mihomo.yaml          # 生成的 Mihomo 运行配置
│   └── proxy.env            # Shell 代理环境变量文件（HTTP/HTTPS + NO_PROXY）
├── data/
│   └── cores/               # 用户态更新的 Mihomo 内核（含回滚副本）
└── cache/
    ├── mihomo.pid           # 进程身份校验记录
    └── logs/                # 轮转日志（最多 4 × 20 MiB）
```

## 致谢

- [Mihomo (MetaCubeX)](https://github.com/MetaCubeX/mihomo) — 代理核心
- [Clash Verge Rev](https://github.com/clash-verge-rev/clash-verge-rev) — 设计与工作流参考
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — 终端应用框架
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) — 终端样式与布局
- [Bubbles](https://github.com/charmbracelet/bubbles) — 终端交互组件
- [goja](https://github.com/dop251/goja) — 嵌入式 JavaScript 引擎（用于 `global_script.js`）

## 许可证

本项目采用 [GNU General Public License v3.0](LICENSE) 开源许可。内置核心及第三方依赖遵循各自许可证。
