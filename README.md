# wsl-pasteshot-cli

[![release](https://img.shields.io/github/v/release/serpiko-git/wsl-pasteshot-cli)](https://github.com/serpiko-git/wsl-pasteshot-cli/releases) · [한국어](README.ko.md)

CLI tool that monitors the Windows clipboard for screenshots, making them pasteable in WSL (e.g. Claude Code CLI, Codex CLI, ...) while preserving Windows paste functionality.

Take a screenshot on Windows, then paste in your WSL terminal — you get a file path. Paste in Paint — you get the image. Paste in Explorer — you get the file. All at the same time.

![Demo](assets/demo.gif)

> **wsl-pasteshot-cli** is a fork of [Nailuu/wsl-screenshot-cli](https://github.com/Nailuu/wsl-screenshot-cli) (MIT).
> It adds a fix for Office copies: PowerPoint/Word/Visio shapes copied while the daemon runs
> now paste back as editable shapes instead of a single flattened picture. See [CHANGELOG](CHANGELOG.md).

### Quick Start

```bash
wsl-pasteshot-cli start --daemon   # start monitoring
wsl-pasteshot-cli status           # check it's running
wsl-pasteshot-cli stop             # stop monitoring
wsl-pasteshot-cli update           # update to latest version
```

## Installation

### Quick install (recommended)

```bash
curl -fsSL https://raw.githubusercontent.com/serpiko-git/wsl-pasteshot-cli/main/scripts/install.sh | bash
```

This downloads the latest binary to `~/.local/bin/`. No Go toolchain required.

**Coming from wsl-screenshot-cli?** Run the same command. The installer stops the old daemon,
switches your `~/.bashrc` auto-start and Claude Code hooks to `wsl-pasteshot-cli` (backups are kept as
`*.bak-wsl-pasteshot-cli`), and tells you where the old binary is so you can remove it.

### Via Go

```bash
go install github.com/serpiko-git/wsl-pasteshot-cli@latest
```

### From source

```bash
git clone https://github.com/serpiko-git/wsl-pasteshot-cli.git
cd wsl-pasteshot-cli
go build -o wsl-pasteshot-cli .
```

### Auto-start options

**Option 1** — Auto-start with your shell (add to `~/.bashrc` or `~/.zshrc`):

```bash
wsl-pasteshot-cli start --daemon --quiet
```

> **Tip:** The `--quiet` flag prevents the `Polling process is already running` message from appearing each time you open a new terminal.

> **Note:** The install script places the binary in `~/.local/bin/`, which is typically added to PATH by `~/.profile` (login shells only). If you get `command not found` in `.bashrc`, add this **before** the line above:
> ```bash
> if [ -d "$HOME/.local/bin" ] && [[ ":$PATH:" != *":$HOME/.local/bin:"* ]]; then
>     export PATH="$HOME/.local/bin:$PATH"
> fi
> ```

**Option 2** — Auto-start/stop with Claude Code hooks (add to `~/.claude/settings.json`):

```json
{
  "hooks": {
    "SessionStart": [
      {
        "matcher": "",
        "hooks": [
          {
            "type": "command",
            "command": "wsl-pasteshot-cli start --daemon --quiet 2>/dev/null; echo 'wsl-pasteshot-cli started'"
          }
        ]
      }
    ],
    "SessionEnd": [
      {
        "matcher": "",
        "hooks": [
          {
            "type": "command",
            "command": "wsl-pasteshot-cli stop 2>/dev/null"
          }
        ]
      }
    ]
  }
}
```

## How It Works

```mermaid
graph LR
    subgraph WSL
        CLI["wsl-pasteshot-cli"]
        Poller
        GoClient["Clipboard Client"]
    end

    subgraph Windows
        PS["PowerShell · STA"]
        DotNet[".NET Clipboard API"]
        CB["Clipboard"]
    end

    subgraph Output
        PNG["SHA256.png"]
    end

    CLI -- "start / stop / status" --> Poller
    Poller -- "poll every 250ms" --> GoClient
    GoClient -- "stdin / stdout" --> PS
    PS -- "CHECK" --> DotNet
    DotNet -- "read image" --> CB
    Poller -- "save & dedup" --> PNG
```

A persistent `powershell.exe -STA` subprocess handles all clipboard access via a simple stdin/stdout text protocol (`CHECK` / `UPDATE` / `EXIT`). The Go side polls by sending `CHECK` commands; PowerShell uses pre-compiled .NET Clipboard APIs (`System.Windows.Forms.Clipboard`) for change detection — no runtime C# compilation, so it works even when EDR products (SentinelOne, CrowdStrike, etc.) block `csc.exe`. `DoEvents()` pumps Windows messages to keep the STA thread responsive — preventing freezes in Explorer, Snipping Tool, and other apps during clipboard operations.

When a new screenshot is detected, the poller:

1. Receives the image as base64 PNG from PowerShell
2. Deduplicates by SHA256 hash and saves to disk
3. Converts the WSL path to a Windows path via `wslpath -w`
4. Tells PowerShell to set three clipboard formats at once

### What Happens When You Paste

After a screenshot is captured, the clipboard contains three formats simultaneously:

| Where you paste | Clipboard format | What you get |
|---|---|---|
| WSL terminal (Ctrl+Shift+V) | `CF_UNICODETEXT` | File path: `/tmp/.wsl-pasteshot-cli/<hash>.png` |
| Windows image app (Paint, etc.) | `CF_BITMAP` | The screenshot as an image |
| Windows Explorer / file dialog | `CF_HDROP` | The PNG file (paste-as-file) |

## Usage

### Start

```bash
# Foreground (useful for debugging)
wsl-pasteshot-cli start

# Background daemon (typical usage)
wsl-pasteshot-cli start --daemon

# Custom interval and output directory
wsl-pasteshot-cli start --daemon --interval 1000 --output ~/screenshots/

# Debug mode — logs all PowerShell I/O
wsl-pasteshot-cli start --verbose
```

| Flag | Short | Default | Description |
|---|---|---|---|
| `--daemon` | `-d` | `false` | Run as a background daemon |
| `--interval` | `-i` | `250` | Polling interval in ms (100–5000) |
| `--output` | `-o` | `/tmp/.wsl-pasteshot-cli/` | Directory to store PNGs |
| `--quiet` | `-q` | `false` | Suppress informational messages |
| `--verbose` | `-v` | `false` | Log all PowerShell I/O for debugging |

### Status

```bash
$ wsl-pasteshot-cli status
Status:       running
PID:          12345
Uptime:       2h 15m 30s
CPU usage:    2.5%
Memory:       45.2 MB
Screenshots:  127
Output dir:   /tmp/.wsl-pasteshot-cli/
Log file:     /tmp/.wsl-pasteshot-cli.log
```

### Stop

```bash
wsl-pasteshot-cli stop
```

### Update

```bash
wsl-pasteshot-cli update
```

Updates to the latest release from GitHub. If the daemon is running, it will be stopped before updating. Re-running the install script when already on the latest version will skip the download.

## Prerequisites

- **WSL2** with Windows interop enabled
- **PowerShell** accessible from WSL (`powershell.exe` must be in PATH)
- **Go 1.25+** (only if building from source)

## Tests

### Requirements

- **Go 1.25+**
- **gcc** — required for the `-race` flag (cgo dependency). Install with:
  ```bash
  sudo apt update && sudo apt install -y gcc
  ```

### Running tests

Run the full suite with the race detector:

```bash
CGO_ENABLED=1 go test -race -count=1 -v ./...
```

Without gcc, you can still run tests without race detection:

```bash
go test -count=1 -v ./...
```

## Project Structure

```
├── main.go                        # Entry point
├── cmd/
│   ├── root.go                    # Root cobra command
│   ├── start.go                   # start command (flags, daemon/foreground)
│   ├── status.go                  # status command (process diagnostics)
│   ├── stop.go                    # stop command (SIGTERM)
│   └── update.go                  # update command (self-update via install script)
└── internal/
    ├── clipboard/
    │   ├── clipboard.go           # Go ↔ PowerShell client (stdin/stdout pipes)
    │   └── clipboard.ps1          # Embedded PowerShell script (Win32 clipboard)
    ├── daemon/
    │   ├── daemon.go              # Daemonize, PID management, lifecycle
    │   └── status.go              # /proc parsing (CPU, memory, uptime)
    ├── platform/
    │   └── platform.go            # WSL environment checks
    └── poller/
        └── poller.go              # Poll loop, SHA256 dedup, circuit breaker
```
