# AGENTS.md — zi

`zi` is a macOS CLI tool for managing [Zed](https://zed.dev) editor extensions from the terminal.
It installs extensions as **dev extensions** (symlinks) sourced from a local clone of `zed-industries/extensions`.

## Tech stack

- **Language**: Go 1.22+
- **Module**: `github.com/thejones/zi`
- **CLI framework**: [Cobra](https://github.com/spf13/cobra)
- **TUI**: [Bubbletea](https://github.com/charmbracelet/bubbletea) + [Bubbles](https://github.com/charmbracelet/bubbles) + [Lipgloss](https://github.com/charmbracelet/lipgloss)
- **TOML parsing**: [BurntSushi/toml](https://github.com/BurntSushi/toml)
- **Platform**: macOS only (hardcoded `~/Library/Application Support/Zed` paths)

## Repo layout

```
main.go               Entry point — calls cmd.Execute()
cmd/
  root.go             Cobra root command, version constant
  install.go          `zi install` — init submodule + symlink + update index.json
  remove.go           `zi remove` (aliases: rm, uninstall)
  list.go             `zi manage` — Bubbletea interactive picker
  installed.go        `zi installed` — show currently installed extensions
  sync.go             `zi sync` — pull latest registry
internal/zed/
  paths.go            Path helpers + EnsureRepo (clone/auto-sync logic)
  manifest.go         Parse extension.toml → ExtensionManifest struct
  index.go            Load/save Zed's index.json, IsInstalled, IsDevInstalled
```

## Commands

```
zi manage           Interactive TUI picker (type to filter, space to select, enter to install)
zi mgmt             Alias for zi manage
zi install <name>…  Install one or more extensions by name
zi i <name>…        Alias for zi install
zi remove <name>…   Remove an installed extension
zi installed        List currently installed extensions (◆ = dev/symlink)
zi sync             Pull latest from the extensions registry
```

## Build, test, run

```bash
# Build
go build ./...

# Run locally without installing
go run . <command>

# Install to $GOPATH/bin
go install .

# Tests
go test ./...

# Vet + lint (no linter config in repo — use go vet as minimum)
go vet ./...
```

## Runtime paths

| Resource | Path |
|---|---|
| Extensions registry cache | `~/.cache/zi/extensions` |
| Installed extensions dir | `~/Library/Application Support/Zed/extensions/installed/` |
| Zed extension index | `~/Library/Application Support/Zed/extensions/index.json` |

## Environment variables

| Variable | Purpose |
|---|---|
| `ZI_EXTENSIONS_REPO` | Override registry path (user-managed clone; auto-sync is skipped) |

## How `install` works

1. `zed.EnsureRepo()` — clone registry if missing; auto-sync if `FETCH_HEAD` is >24 h old.
2. `git submodule update --init --recursive extensions/<name>` — pulls the extension source.
3. `os.Symlink(extSrc, installedDir/<name>)` — creates the dev extension symlink.
4. Parse `extension.toml` → `ExtensionManifest`, write entry with `"dev": true` into `index.json`.

Zed detects the symlink via its filesystem watcher (usually instant, no restart required).

## Key types

```go
// internal/zed/manifest.go
type ExtensionManifest struct { ID, Name, Version, Description, Repository string; … }

// internal/zed/index.go
type ExtensionIndex struct {
    Extensions map[string]ExtensionIndexEntry
    Themes     map[string]any
    Languages  map[string]any
}
type ExtensionIndexEntry struct {
    Manifest *ExtensionManifest
    Dev      bool
}
```

## Coding conventions

- Errors wrapped with `fmt.Errorf("context: %w", err)`.
- Best-effort operations (e.g. `git fetch`, `git pull`) swallow errors and print a warning rather than fatally exiting.
- `cmd/` packages are thin — side-effect-free Zed logic lives in `internal/zed/`.
- New commands follow the Cobra `init()` + `rootCmd.AddCommand(…)` pattern.
- No test files exist yet; unit tests belong alongside the package they test (`*_test.go`).
