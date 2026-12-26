# taskr

A file-based issue tracker for the command line. Tickets are plain markdown files — version-controlled, greppable, and independently grabbable by agents or humans.

## How it works

`taskr init` creates a `.tickets/` directory in your project. Each ticket is a markdown file with YAML frontmatter (`TKT-mfk3z8q2x7.md`). Closed tickets are archived to `.tickets/archive/`. Everything lives alongside your code.

## Install

**Linux / macOS:**

```sh
curl -fsSL https://raw.githubusercontent.com/ro-56/taskr/main/install.sh | bash
```

**Windows (PowerShell):**

```powershell
irm https://raw.githubusercontent.com/ro-56/taskr/main/install.ps1 | iex
```

To install a specific version, set `TASKR_VERSION`. On Linux and macOS it must come right before `bash`, not before `curl`:

```sh
curl -fsSL https://raw.githubusercontent.com/ro-56/taskr/main/install.sh | TASKR_VERSION=v1.0.2 bash
```

```powershell
$env:TASKR_VERSION = 'v1.0.2'; irm https://raw.githubusercontent.com/ro-56/taskr/main/install.ps1 | iex
```

Pre-built binaries for all platforms are available on the [releases page](https://github.com/ro-56/taskr/releases).

**Build from source** (requires Go):

```sh
go install github.com/ro-56/taskr@latest
```

Or:

```sh
git clone https://github.com/ro-56/taskr
cd taskr
go build -o taskr .
```

## Uninstall

**Linux / macOS:**

```sh
curl -fsSL https://raw.githubusercontent.com/ro-56/taskr/main/uninstall.sh | bash
```

**Windows (PowerShell):**

```powershell
irm https://raw.githubusercontent.com/ro-56/taskr/main/uninstall.ps1 | iex
```

## Quick start

```sh
taskr init                        # set up .tickets/ in current directory
taskr add "Fix login timeout"     # create a ticket, prints its ID
taskr start TKT-mfk3z8q2x7        # mark in_progress
taskr close TKT-mfk3z8q2x7 --summary "shipped in abc1234"
```

## Commands

### Setup

| Command | Description |
|---------|-------------|
| `taskr --version` / `taskr -v` | Print the binary version and exit. |
| `taskr init` | Create `.tickets/` and `.tickets/config.json`. Re-running on an initialized project is a no-op. |
| `taskr init --prefix FOO` | Set a custom prefix (default: uppercased directory name). |

### Tickets

| Command | Description |
|---------|-------------|
| `taskr add "title"` | Create a ticket. Returns its ID. |
| `taskr show <id>` | Show frontmatter, body, and dependency graph. Accepts short IDs. |
| `taskr update <id>` | Update one or more ticket fields non-interactively. |
| `taskr start <id>` | Set status to `in_progress`. |
| `taskr close <id>` | Close and archive a ticket. |

`taskr add` flags:

| Flag | Default | Description |
|------|---------|-------------|
| `--type` | `task` | Ticket type: `bug`, `feature`, `task`, `epic`, `chore` |
| `--priority` | `2` | Priority `0`=critical … `3`=low |
| `--mode` | `hitl` | Mode: `afk` or `hitl` |
| `--tags` | _(none)_ | Comma-separated tags |
| `--body` | _(empty)_ | Initial ticket body (markdown; `-` reads piped text) |

`taskr update` flags (only supplied flags are changed):

| Flag | Description |
|------|-------------|
| `--title` | New title |
| `--priority` | New priority (`0`–`3`) |
| `--mode` | New mode (`afk` or `hitl`) |
| `--tags` | Comma-separated tags (replaces existing) |
| `--body` | New body content (replaces existing; empty string clears body; `-` reads piped text) |
| `--append` | Text to add at the end of the body, after a blank line (`-` reads piped text). Can't be combined with `--body` |

Piping avoids quoting problems with longer markdown. An empty pipe is refused, so a failed command can't clear a ticket:

```sh
cat notes.md | taskr update TKT-mfk3z8q2x7 --append -
```

`taskr close` flags: `--summary` (optional note appended to the ticket before archiving)

### Finding work

| Command | Description |
|---------|-------------|
| `taskr ready` | Non-terminal, unblocked tickets sorted by priority, then by most recently updated. |
| `taskr ready --mode afk` | Only agent-runnable tickets. |
| `taskr blocked` | Tickets with at least one open or in-progress dependency. |
| `taskr list` / `taskr ls` | List all active tickets with ID, status, and title. |
| `taskr list --status <status>` | Filter by status (`open`, `in_progress`, `closed`). |
| `taskr list --tags` | Print all unique tags across active tickets. |
| `taskr list --count` | Print per-status ticket counts. |

### Dependencies

| Command | Description |
|---------|-------------|
| `taskr link <dependent> <depends-on>` | Add a dependency (cycle-checked). |
| `taskr unlink <dependent> <depends-on>` | Remove a dependency. |
| `taskr prune <id>` | Clear a ticket's own dependencies and remove it from all other tickets' dependency lists. |
| `taskr dep-tree <id>` | ASCII tree of first-degree dependencies. |
| `taskr dep-tree <id> --full` | Fully recursive tree. |

### Related tickets

| Command | Description |
|---------|-------------|
| `taskr relate <id> <id> [id ...]` | Create bidirectional related links between all provided tickets. Accepts two or more IDs. |

### Maintenance

| Command | Description |
|---------|-------------|
| `taskr check` | Validate all tickets and report invariant violations. Exits non-zero if any are found. |

### Agent skill

| Command | Description |
|---------|-------------|
| `taskr skill install` | Write the agent skill to `.claude/skills/taskr/SKILL.md`. Run it again to update. |
| `taskr skill install --agents` | Also write it to `.agents/skills/taskr/SKILL.md`. |
| `taskr skill check <n>` | Exit non-zero unless skill version `n` is the one this taskr needs. |

## Agent skill

The skill teaches coding agents to use taskr: the commands, and how to pick, start, and close tickets. Run `taskr skill install` in the project root and commit the file.

- Claude Code reads `.claude/skills`. Add `--agents` for agents that read `.agents/skills`, such as Codex and Gemini CLI. Later installs update both copies.
- Installing overwrites local edits to the file. Put project-specific rules in `CLAUDE.md` or `AGENTS.md`.
- The skill has its own version number, separate from taskr's. It tells agents to run `taskr skill check` first, and to stop using taskr and report it if the versions don't match. You only need to reinstall after a taskr release that changes the skill.

## Ticket schema

```yaml
---
id: TKT-mfk3z8q2x7
title: "Fix login timeout"
status: open           # open | in_progress | closed
type: task             # bug | feature | task | epic | chore
priority: 2            # 0 = critical, 1 = high, 2 = medium, 3 = low
mode: hitl             # afk (agent-runnable) | hitl (needs a human)
created: '2026-01-01T00:00:00Z'
updated: '2026-01-01T00:00:00Z'
dependencies: []
links: []
tags: []
---
```

**Priority:** `0` = critical (highest), `3` = low. Default: `2`.

**Mode:** `afk` tickets can be picked up by an agent without human involvement. `hitl` tickets require a human in the loop.

**Blocking:** a ticket is blocked if any of its `dependencies` has status `open` or `in_progress`.

## Ticket IDs

IDs look like `TKT-mfk3z8q2x7`: the creation time followed by two random characters. They sort by creation time and need no shared counter, so tickets can be created in parallel from several processes, worktrees, or branches.

Any command that takes an ID also accepts:

- the ID without its prefix: `taskr show mfk3z8q2x7`
- its last 4 or more characters: `taskr show q2x7`

An exact match always wins. If several tickets end the same way, taskr lists them and exits with an error.

Tickets created by earlier versions keep their IDs (`TKT-42`, `TKT-a3f8bc2d`) and work the same way, so `taskr show 42` still finds `TKT-42`.

## Releasing

The git tag is the version, so there is no number to edit in the code. Pushing a tag that starts with `v` runs the tests, builds the binaries, and publishes them as a GitHub release:

```sh
git checkout main && git pull
git tag v1.2.3
git push origin v1.2.3
```

Choose the number by what changed since the last release:

- **Patch** (`v1.2.3` to `v1.2.4`): bug fixes only.
- **Minor** (`v1.2.3` to `v1.3.0`): new commands or flags, and changes that keep existing projects working.
- **Major** (`v1.2.3` to `v2.0.0`): changes that break existing projects or scripts. Go also requires adding `/v2` to the module path in `go.mod` and the imports, or `go install` won't find the release.

The tagged commit must be on `main`. If it isn't, or if the tests fail, nothing is published. A published release can't be changed, so fix a bad one by releasing the next patch version.

## License

MIT
