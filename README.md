# mailbar

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

一个用 Go 编写的 **macOS 菜单栏邮件检查器**。它周期性地通过 IMAP 协议拉取邮箱新邮件，按用户自定义规则进行匹配，命中后在菜单栏图标上显示角标数量，并通过 macOS 系统通知提醒用户。

核心定位：轻量、常驻菜单栏，只关注「你关心的邮件」，避免被无关邮件打扰。

## 功能特性

- 📨 **IMAP 增量拉取**：基于 UID 增量获取新邮件，首次运行仅回看最近 N 封，避免长邮箱启动缓慢。
- 🎯 **灵活规则匹配**：支持发件人、标题子串匹配与标题正则匹配，多字段 AND 语义，大小写不敏感。
- 🔔 **系统通知**：通过 macOS 原生通知提醒，可限制每轮通知数量，防止通知风暴。
- 🧩 **菜单栏角标**：命中时图标切换为告警态并显示数量，菜单内列出最近 5 条匹配邮件。
- 🆔 **IMAP ID 支持**：兼容网易系邮箱（如 163）对客户端身份标识的要求。
- ⚡ **预编译优化**：规则在启动时一次性编译（小写转换 + 正则预编译），运行时匹配开销极小。

## 技术栈

| 领域 | 选型 |
|------|------|
| 语言 | Go 1.21 |
| 菜单栏 | [`fyne.io/systray`](https://github.com/fyne-io/systray)（需 CGO） |
| 邮件协议 | [`emersion/go-imap`](https://github.com/emersion/go-imap) |
| IMAP ID | [`emersion/go-imap-id`](https://github.com/emersion/go-imap-id) |
| 配置 | [`BurntSushi/toml`](https://github.com/BurntSushi/toml) |
| 通知 | `osascript`（macOS 原生 AppleScript） |
| 图标 | `//go:embed` 内嵌 PNG |

## 目录结构

```
mailbar/
├── main.go             # 程序入口、菜单栏 UI、检查循环
├── checker.go          # IMAP 连接、拉取新邮件、状态持久化
├── config.go           # 配置定义、加载、校验
├── rules.go            # 规则编译与匹配（AND 语义）
├── notify.go           # macOS 系统通知发送
├── icon.go             # embed 内嵌图标
├── gen_icons.go        # 图标生成脚本（build ignore）
├── rules_test.go       # 规则匹配单元测试
├── config.toml         # 真实配置（已 gitignore，含凭据，需自行创建）
├── config.example.toml # 配置示例
├── icons/              # mail.png / mail_alert.png
├── Makefile            # build / clean / run / test
└── go.mod / go.sum
```

## 快速开始

### 环境要求

- macOS（依赖 `osascript` 与 systray 的菜单栏行为）
- Go 1.21+
- CGO 工具链（systray 依赖，macOS 下需 Xcode Command Line Tools）

### 构建

```bash
make build   # CGO_ENABLED=1，带 -s -w 裁剪符号表
make run     # 构建后直接运行
make test    # 运行单元测试
make clean
```

### 配置

复制示例配置并填写你的邮箱信息：

```bash
cp config.example.toml config.toml
```

```toml
[server]
host = "imap.example.com"
port = 993
username = "user@example.com"
password = "your-password-here"
use_tls = true

# 检查间隔（秒），默认 300（5 分钟），最小 30
check_interval = 300

# 每次最多获取的新邮件数量，默认 50
max_fetch = 50

# 匹配规则（可定义多条，所有非空字段为 AND 关系）
# 支持字段：name, sender, subject, regex

[[rules]]
name = "老板邮件"
sender = "boss@company.com"

[[rules]]
name = "紧急关键词"
subject = "urgent"

[[rules]]
name = "CI/CD 告警"
regex = "(?i)(build failed|pipeline.*error|deploy.*failed)"

[[rules]]
name = "特定发件人+关键词"
sender = "alerts@service.com"
subject = "production"

[notify]
enabled = true
# 每次检查最多发送的通知数量，默认 5
max_per_cycle = 5
```

运行时优先读取当前目录的 `config.toml`，不存在则读取 `~/Library/Application Support/mailbar/config.toml`。

> **网易系邮箱（163/126 等）提示**：需使用 IMAP 授权码而非登录密码，程序已通过 IMAP ID 命令声明客户端身份。

## 工作流程

```
启动 → 加载 config.toml → 编译规则 → 加载 State
  ↓
systray.Run → onReady（建菜单、起循环、首次检查）
  ↓
runCheckLoop ←──── 手动「立即检查」
  │  （每 check_interval 秒）
  ▼
doCheck:
  FetchNewEmails   (IMAP 增量拉取)
  → MatchEmail     (规则匹配)
  → 更新图标/角标/菜单槽位
  → NotifyMatches  (系统通知)
  → SaveState      (记录 HighestUID)
```

### 规则匹配语义

- `sender`：发件人子串匹配（大小写不敏感）
- `subject`：标题子串匹配（大小写不敏感）
- `regex`：标题正则匹配
- **所有非空字段为 AND 关系**；全空规则匹配所有邮件
- 一封邮件可同时命中多条规则

## 状态持久化

程序仅记录已处理邮件的最高 UID，存于 `~/Library/Application Support/mailbar/state`（纯文本数字）。删除该文件可使下次启动重新回看最近 `max_fetch` 封邮件。

## 测试

```bash
make test
```

覆盖规则编译、单字段匹配、组合 AND 语义、多规则命中、空规则全匹配、非法正则报错等路径。

## 许可证

本项目基于 [MIT License](LICENSE) 开源。

第三方依赖许可证（均与 MIT 兼容）：

| 依赖 | 许可证 |
|------|--------|
| `fyne.io/systray` | Apache-2.0 |
| `BurntSushi/toml` | MIT |
| `emersion/go-imap` | MIT |
| `emersion/go-imap-id` | MIT |
| `emersion/go-sasl` | MIT |
| `godbus/dbus/v5` | BSD-2-Clause |
| `golang.org/x/sys` | BSD-3-Clause |
| `golang.org/x/text` | BSD-3-Clause |

## 安全说明

- `config.toml` 含邮箱凭据，已在 `.gitignore` 中排除，请勿提交。
- 凭据目前以明文存储于配置文件，建议后续接入 macOS Keychain 加密管理。
- 仅检查 INBOX，暂不支持自定义文件夹。
