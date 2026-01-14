# Persona Sync

A powerful CLI tool designed to synchronize **Agents** and **Skills** presets for Claude and Antigravity environments. It respects existing configurations with safety mechanisms (backup/overwrite prompts) and supports automated releases.

## Features

- **Smart Merging**: Merges `agents/` and `skills/` directories to their respective target locations.
  - **Source wins**: Files in source overwrite files in destination (on conflict)
  - **Destination preserved**: Files only in destination are kept (not deleted)
  - **Recursive**: All nested subdirectories are merged
- **Safety First**: Detects existing configurations (1-level deep) and prompts for action:
  - **Proceed**: Merge with source (requires explicit 'Y').
  - **Backup**: Automatically creates timestamped backups (e.g., `persona-backup-20260114-223312/`) before merging.
- **Atomic Configuration**: Managed via a simple `config.json`.
- **Versioning**: Integrated version reporting via CLI.
- **CI/CD Ready**: Automated testing and multi-platform releases (Linux, Windows, macOS) via GoReleaser and GitHub Actions.

## Installation

### Homebrew (macOS & Linux)

```bash
brew install heruujoko/tap/persona
```

### From Source

```bash
# Clone the repository
git clone https://github.com/herujokoutomo/ag-claude-shared-preset.git
cd ag-claude-shared-preset

# Build the binary
cd src
go build -o ../persona
```

You can then run `./persona` from the root directory.

## Usage

```bash
./persona [flags]
```

### Flags

| Flag | Description |
| :--- | :--- |
| `-c <path>` | Path to config file (default: `./config.json`) |
| `-force` | Skip all prompts and merge automatically. |
| `-version` | Display version information. |
| `-help` | Display usage information and examples. |

### Examples

```bash
# Interactive mode (prompts on conflict)
./persona

# Use a custom configuration file
./persona -c ~/my-config.json

# Force merge (headless/CI mode)
./persona -force

# Check version
./persona -version
```

## Configuration

The tool requires a `config.json` file. By default, it looks in the current working directory.

**Example `config.json`:**

```json
{
    "claude_base_path": "~/.claude/",
    "antigravity_base_path": "~/.gemini/antigravity"
}
```

- `claude_base_path`: Target directory for `agents/`.
- `antigravity_base_path`: Target directory for `skills/`.

## Development

### Prerequisites
- Go 1.21 or higher

### Running Tests
Unit tests use a TDD approach and cover all critical logic including file operations and flag handling.

```bash
cd src
go test ./... -v
```

### Building Locally

```bash
cd src
# Build for current OS
go build -o ../persona .

# Build for Linux (cross-compile)
CGO_ENABLED=0 GOOS=linux go build -o ../persona-linux .
```

### Release Process
Releases are automated using [GoReleaser](https://goreleaser.com/) and GitHub Actions.

1.  **Commit** your changes.
2.  **Tag** the commit with a version number (semantic versioning recommended):
    ```bash
    git tag v1.0.0
    git push origin v1.0.0
    ```
3.  The **CI/CD pipeline** will automatically:
    - Run tests.
    - Build binaries for Linux, Windows, and macOS.
    - Create a GitHub Release with artifacts.
