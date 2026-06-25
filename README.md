# zi — Zed Extension Installer

A CLI tool for managing Zed editor extensions from the terminal. Installs extensions as dev extensions (symlinks) from a local clone of `zed-industries/extensions`.

## Install

```bash
cd tools/zi && go install .
```

Requires Go 1.22+. On first run, `zi` automatically clones the extensions registry to `~/.cache/zi/extensions` (shallow, ~2MB). No manual setup needed.

To use an existing local clone instead:

```bash
export ZI_EXTENSIONS_REPO="/path/to/zed-industries/extensions"
```

The registry auto-syncs every 24 hours. Force a sync anytime with `zi sync`.

## Usage

```
zi <command> [flags]

Commands:
  manage      Browse and manage extensions interactively (alias: mgmt)
  install     Install one or more extensions by name (alias: i)
  remove      Remove an installed extension (aliases: rm, uninstall)
  installed   Show currently installed extensions
  sync        Pull latest from the extensions registry
```

## Examples

```bash
# Interactive picker — type to filter, space to select, enter to install
zi manage

# Install directly
zi install kiro sql tokyo-night

# Remove
zi remove kiro

# See what's installed (◆ = dev/symlink)
zi installed

# Pull latest registry
zi sync
```

## How it works

1. Inits the git submodule for the extension in the registry repo
2. Symlinks it into `~/Library/Application Support/Zed/extensions/installed/`
3. Updates Zed's `index.json` with the manifest and `"dev": true`

Zed picks up the extension on its next filesystem watch cycle (usually instant).

## Interactive list keys

| Key | Action |
|-----|--------|
| Type | Filter extensions |
| ↑/↓ | Navigate |
| Space | Toggle selection |
| Enter | Install selected |
| d | Remove highlighted (if installed) |
| Esc/q | Quit |

## Platform

macOS only (hardcoded `~/Library/Application Support/Zed` path).
