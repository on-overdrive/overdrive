<h1 align="center">Overdrive 🚀</h1>

<p align="center">
  <a href="README.md">English</a> ·
  <a href="README.fr.md">Français</a> ·
  <a href="README.es.md">Español</a> ·
  <strong>中文</strong> ·
  <a href="README.ar.md">العربية</a>
</p>


<p align="center">
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/license-MIT-blue"></a>
  <a href="https://github.com/on-overdrive/overdrive/actions/workflows/continuous-integration.yml"><img alt="Continuous integration" src="https://github.com/on-overdrive/overdrive/actions/workflows/continuous-integration.yml/badge.svg?branch=main"></a>
  <img alt="macOS" src="https://img.shields.io/badge/macOS-supported-000000?logo=apple&logoColor=white">
  <img alt="Linux" src="https://img.shields.io/badge/Linux-supported-FCC624?logo=linux&logoColor=black">
  <img alt="Windows" src="https://img.shields.io/badge/Windows-supported-0078D4">
</p>

<p align="center">
  <a href="https://on-overdrive.github.io/#film"><img alt="Overdrive 窗口：项目及其任务、与智能体的对话，以及带检查结果的拉取请求" src="docs/assets/overdrive-4.png"></a>
</p>

<p align="center">
  <a href="https://on-overdrive.github.io/#film">观看 45 秒有声演示</a>
</p>

面向编程智能体的轻量级、本地优先的桌面控制台。

让 Claude Code、Codex、OpenCode、Pi、Kimi Code 或任意命令行智能体并行工作，各自拥有独立的
git worktree 和真实终端。审查 diff、暂存并提交，为每个任务提供专属上下文，
重启后恢复会话，并在智能体提问或完成时收到通知。

- **原生轻量**：Go + Wails，单个二进制文件，不捆绑 Chromium。
- **本地优先**：无需账号、无中转服务、无遥测。
- **深度集成智能体**：通过 hooks 获得可靠状态，精确恢复会话。
- **专属上下文**：可复用的上下文配置，加上每个任务的笔记、固定文件和问题描述，
  一并交给每个智能体。
- **主题与插件**：JSON 主题和声明式插件。

## 功能

- **Worktree**：每个任务都有自己的分支和 worktree，可基于基础分支、任意修订版本
  或已有分支。先复制 `.env` 等共享文件并运行初始化脚本
  （[配置](docs/configuration.md)）。
- **终端优先**：智能体在伪终端中呈现其真实界面（使用 xterm.js 绘制），旁边可分屏
  打开 shell，每个任务单独保存布局。
- **智能体**：内置 Claude Code、Codex、OpenCode、Pi 和 Kimi Code，也支持在设置或插件中声明的任意
  命令行智能体。
- **审查与提交**：查看与基础分支的 diff，按文件或代码块暂存和丢弃，提交并推送。
- **拉取请求看护**：在 GitHub、GitLab 或 Gitea 上，Overdrive 每隔几分钟检查任务的
  拉取请求，将其变基到基础分支，并让智能体解决冲突、修复失败的检查、回复审查意见。
- **用量限制**：按当前速度预估何时会达到 Claude 套餐的限额。
- **智能体移交**：将一个会话的工作交给另一个智能体，并附上你的笔记和之前的对话。
- **会话恢复**：每个任务都能恢复其智能体的上一次对话，即使重启之后。
- **命令行**：智能体可以创建 worktree、启动任务、安排定时任务和修改 worktree hooks
  （[命令行](docs/command-line.md)）。
- **通知**：当智能体提问、完成一轮或失败时发送系统通知。
- **键盘操作**：命令面板（`Cmd+K`）以及任务、窗格和面板的快捷键。
- **主题与插件**：浅色、深色、内置及自定义主题，以及声明式插件
  （[主题与插件](docs/plugins.md)）。

<p align="center">
  <img alt="一个智能体、其下方的 shell，以及带分支检查结果的源代码管理面板" src="docs/assets/overdrive-2.png">
</p>

<p align="center">
  <img alt="拉取请求看板：待返工、待审查、已批准和草稿" src="docs/assets/overdrive-3.png">
</p>

## 安装

macOS 和 Linux：

```sh
curl -fsSL https://raw.githubusercontent.com/on-overdrive/overdrive/main/install.sh | sh
```

Windows（PowerShell）：

```powershell
irm https://raw.githubusercontent.com/on-overdrive/overdrive/main/install.ps1 | iex
```

每个[发布版本](https://github.com/on-overdrive/overdrive/releases)还提供 Windows
安装程序、macOS 磁盘映像以及脚本所安装的压缩包。`install.sh --help` 列出可用选项，
如 `--version` 和 `--uninstall`；`install.ps1` 接受 `-Version` 和 `-Uninstall`。

overdrive 每隔几小时检查一次更新，并展示新版本带来的内容。更新在后台下载，重启时
应用。在 macOS 上，终端、智能体和脚本在重启期间继续运行；在其他平台上，重启可能会等待
正在运行的智能体会话和脚本结束。Linux 需要
GTK 4 和 WebKitGTK 6.0，所有平台都需要 git。

## 开发

环境要求：Go 1.26、Node 24、Wails v3 CLI（`go install github.com/wailsapp/wails/v3/cmd/wails3@latest`）。

```sh
wails3 task dev    # 以热重载方式运行
wails3 task test   # Go 和前端测试
wails3 task build  # 生产构建，输出到 bin/
```

发布版本时，先在 `CHANGELOG.md` 的 `Unreleased` 下描述改动，再运行
`wails3 task release VERSION=x.y.z`：该标签会构建安装程序和压缩包并发布版本，
以这一节作为发布说明。

开发版来自 `develop` 分支：在该分支上运行 `wails3 task release VERSION=x.y.z-dev`。
该标签会发布一个预发布版本，只提供给在设置中选择开发版渠道的用户，改动仍保留在
`Unreleased` 下，留给稳定版。

贡献代码前请阅读 [docs/conventions.md](docs/conventions.md)。

## 许可证

MIT
