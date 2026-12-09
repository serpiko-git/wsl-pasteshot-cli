# wsl-pasteshot-cli

Windows에서 캡처한 스크린샷을 WSL 터미널(Claude Code, Codex CLI 등)에 바로 붙여넣을 수 있게 해 주는 도구예요. Windows 앱에서의 붙여넣기는 그대로 동작해요.

캡처하고 WSL 터미널에 붙여넣으면 PNG 파일 경로가, 그림판에 붙여넣으면 이미지가, 탐색기에 붙여넣으면 파일이 들어가요. 세 가지가 동시에 돼요.

> [Nailuu/wsl-screenshot-cli](https://github.com/Nailuu/wsl-screenshot-cli)(MIT)의 포크예요.
> 실행 중에 PowerPoint/Word/Visio 도형을 복사하면 한 장짜리 그림으로 뭉개지던 문제를 고쳤어요.
> 자세한 내용은 [CHANGELOG](CHANGELOG.md)를 보세요.

## 설치

```bash
curl -fsSL https://raw.githubusercontent.com/serpiko-git/wsl-pasteshot-cli/main/scripts/install.sh | bash
```

`~/.local/bin/`에 설치돼요. Go는 필요 없어요. 설치 중에 자동 실행 방식을 고를 수 있어요.

1. 터미널을 열 때 자동 실행(`~/.bashrc`)
2. Claude Code 세션 시작/종료 시 자동 실행/종료(`~/.claude/settings.json` 훅)
3. 둘 다

**wsl-screenshot-cli를 쓰고 있었다면** 같은 명령을 실행하면 돼요. 기존 데몬을 멈추고, `~/.bashrc`와 Claude Code 훅을 `wsl-pasteshot-cli`으로 바꿔요(백업은 `*.bak-wsl-pasteshot-cli`). 마지막에 예전 실행 파일 위치를 알려 주니 필요 없으면 지우면 돼요.

## 사용법

```bash
wsl-pasteshot-cli start --daemon   # 백그라운드 실행
wsl-pasteshot-cli status           # 상태 확인
wsl-pasteshot-cli stop             # 종료
wsl-pasteshot-cli update           # 최신 버전으로 업데이트
```

`Win+Shift+S`로 캡처한 뒤 WSL 터미널에서 붙여넣으면 `/tmp/.wsl-pasteshot-cli/<hash>.png` 경로가 들어가요.

## 요구 사항

- WSL2 (Windows interop 활성화)
- WSL에서 `powershell.exe` 실행 가능
- 소스 빌드 시에만 Go 1.25+

자세한 동작 원리와 옵션은 [README.md](README.md)를 보세요.
