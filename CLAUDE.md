# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & test

```sh
# Build (version is injected at link time)
go build -ldflags "-X main.version=1.0.0" -o taskr .

# Run all tests
go test ./...

# Run a single test or package
go test ./internal/tickets/... -run TestAdd
go test ./internal/tickets/... -run TestLink

# Run with verbose output
go test -v ./internal/tickets/...
```

There is no linter config; the standard `go vet ./...` is the only static check in use.

## Architecture

The repo has three parts:

**`cmd/`** — Cobra command definitions. Each file registers exactly one subcommand via a package-level `init()` that calls `rootCmd.AddCommand(...)`. Commands parse flags, resolve the working directory (`os.Getwd()`), and delegate to `internal/tickets`.

**`internal/tickets/`** — All business logic. Functions take `dir string` (the project root) as their first argument. No global state.

**`internal/skill/`** — The agent skill (`SKILL.md`, embedded in the binary) and the logic to install and check it. When a command or flag changes, update `SKILL.md` to match. Any change to `SKILL.md` needs a higher `Version` in `skill.go` and in `SKILL.md` (two places), plus a new hash in the test; `go test ./internal/skill/` fails until all agree.

The **frontmatter is tool-owned**; the **body is user-owned**. Commands only rewrite the body when explicitly asked (e.g., `close --summary`, `update --body`, `update --append`).

### Storage layout

```
.tickets/
  config.json          # { "prefix": "TKT" }
  <PREFIX>-<id>.md      # active tickets (open, in_progress)
  archive/
    <PREFIX>-<id>.md    # closed tickets
```

Ticket IDs are `<PREFIX>-<id>`, where `<id>` is 10 lowercase base-36 characters: 8 for the creation time in milliseconds and 2 random (e.g. `TKT-mfk3z8q2x7`). There is no shared counter, so parallel processes, worktrees, and branches can all create tickets; `add` creates files exclusively and retries if an ID is taken (`id.go`). ID resolution accepts the full ID, the ID without its prefix, or its last 4+ characters; exact matches win. Legacy sequential (`TKT-42`) and 8-hex (`TKT-a3f8bc2d`) IDs remain valid.

### Dependency model

Dependencies are stored as a list of full IDs in the dependent ticket's `dependencies` frontmatter field. `link.go` runs a BFS cycle check before writing. `check.go` validates dangling references and symmetry of `links` (related, non-directional) entries. A ticket is **blocked** if any dependency has status `open` or `in_progress`; it is **ready** if non-terminal and unblocked.

### Adding a new command

1. Create `cmd/<name>.go` — define the `cobra.Command`, wire flags, call `internal/tickets`.
2. Create `internal/tickets/<name>.go` — implement the logic; accept `dir string` as first param.
3. Add tests in `internal/tickets/<name>_test.go` using `t.TempDir()` + `tickets.Init(dir, "TKT")` for isolation.

## Domain model (quick reference)

| Concept | Value |
|---|---|
| Statuses | `open`, `in_progress`, `closed` |
| Types | `bug`, `feature`, `task`, `epic`, `chore` |
| Modes | `afk` (agent-runnable), `hitl` (needs human) |
| Priority | `0`=critical … `3`=low; default `2` |
| ID format | `PREFIX-<id>` (10 lowercase base-36 characters, sorts by creation time) |
| Relationships | `dependencies` (directional, blocking); `links` (symmetric, non-blocking via `relate`) |

### Commands at a glance

| Command | Purpose |
|---|---|
| `init` | Create `.tickets/` scaffold |
| `add` | Create a ticket |
| `show` | Display ticket + dependency graph |
| `update` | Edit fields non-interactively |
| `start` / `close` | Transition status |
| `list` / `ls` | List tickets; `--status`, `--tags`, `--count` |
| `ready` / `blocked` | Work-queue queries |
| `link` / `unlink` / `prune` | Manage `dependencies` |
| `relate` | Add symmetric `links` (2+ IDs) |
| `dep-tree` | ASCII dependency tree |
| `check` | Validate invariants |
| `skill install` / `skill check` | Install the agent skill; check its version |

See `CONTEXT.md` for the full authoritative glossary.
