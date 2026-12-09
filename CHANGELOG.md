# Changelog

## v1.4.0

First release as **wsl-pasteshot-cli**, forked from [Nailuu/wsl-screenshot-cli](https://github.com/Nailuu/wsl-screenshot-cli) v1.3.2.

### Fixed
- **Office copies no longer get flattened.** Office puts a bitmap rendering on the clipboard
  next to its native object formats, so copying PowerPoint/Word/Visio shapes looked like a
  screenshot. The daemon then replaced the whole clipboard, and the shapes pasted back as one
  picture that could not be ungrouped. Copies carrying an Office object format
  (`Art::GVML ClipFormat`, `PowerPoint*`, `Microsoft Word*`, `Visio*`, `Rich Text Format*`)
  are now left untouched. Screenshots are unaffected.

### Changed
- Renamed the command to `wsl-pasteshot-cli`. Runtime files moved to `/tmp/.wsl-pasteshot-cli/`,
  `/tmp/.wsl-pasteshot-cli.pid`, `/tmp/.wsl-pasteshot-cli.log`.
- `wsl-pasteshot-cli update` and the update check now follow this repository's releases.
- The installer migrates an existing wsl-screenshot-cli setup (stops the old daemon,
  rewrites `~/.bashrc` auto-start and Claude Code hooks, keeps backups).
