---
name: taskr
description: Operate taskr, a CLI issue tracker. Use when creating, updating, or querying tickets in a taskr-initialized project (has a .tickets/ directory).
metadata:
  version: "2"
---

<!-- Managed by taskr. `taskr skill install` overwrites this file, so put project-specific rules in CLAUDE.md or AGENTS.md. -->

# taskr

## Before first use

Do these checks once per session, from the project root.

**1. Check that this skill matches the installed taskr:**

```bash
taskr skill check 2
```

If the command fails for any reason, including `unknown command` or taskr not being installed, **stop using taskr**. Tell the user what it printed, including the suggested fix, and let them apply it. Do not run other taskr commands, do not edit `.tickets/` by hand, and do not run the fix yourself.

**2. Check for `.tickets/` in the project root.** If it is absent, ask the user before running `taskr init [--prefix TKT]`, and ask which prefix they want (default: the uppercased directory name). If nobody can answer, stop and report that the project has no `.tickets/`.

**Always run taskr from the project root.** It only looks in the current directory. From a subdirectory, `ready` and `blocked` print nothing and still succeed, and `init` creates a second `.tickets/` there.

## Working through tickets

1. **Pick** a ticket from `taskr ready --mode afk`, taking the first one that is `open`.
   - Skip `in_progress` tickets: `ready` lists them too, but someone is already working on them.
   - Leave `hitl` tickets alone unless the user asks you to work on one. They need a human in the loop.
2. **Read** it with `taskr show <id>`.
3. **Start** it with `taskr start <id>` before doing any work, so that others can see it is taken.
4. **Close** it with `taskr close <id> --summary "..."` only once the work is done and checked. Say in the summary what changed. If you could not finish, leave the ticket open and tell the user why.

If the user names a ticket, work on that one instead of picking. If it is already `in_progress`, check with them first.

## Quick reference

| Goal | Command |
|---|---|
| Create a ticket | `taskr add "<title>" [flags]` |
| Read a ticket (body + deps) | `taskr show <id>` |
| List tickets | `taskr list [--status ...]` (alias: `taskr ls`) |
| Validate ticket data | `taskr check` |
| Begin work | `taskr start <id>` |
| Finish work | `taskr close <id> [--summary "..."]` |
| Edit a ticket | `taskr update <id> [flags]` |
| Add text to a ticket, keeping its body | `taskr update <id> --append "..."` |
| Add a blocking dependency | `taskr link <dependent> <depends-on>` |
| Remove a blocking dependency | `taskr unlink <dependent> <depends-on>` |
| Remove all of a ticket's dependencies, in both directions | `taskr prune <id>` |
| Add non-blocking cross-references | `taskr relate <id1> <id2> [...]` |
| See what's unblocked to work on | `taskr ready [--mode afk]` |
| See what's stuck waiting | `taskr blocked` |
| Visualize dependency chain | `taskr dep-tree <id> [--full]` |

## Ticket IDs

IDs look like `TKT-mfk3z8q2x7`. Older tickets may have IDs such as `TKT-42`. Any `<id>` accepts:

- the full ID
- the ID without its prefix: `mfk3z8q2x7`, or `42`
- its last 4 or more characters: `q2x7`

The start of an ID does not work. If several tickets match, taskr lists them and exits with an error instead of guessing.

## Creating tickets

```bash
taskr add "<title>" [--type bug|feature|task|epic|chore] [--priority 0-3] [--mode afk|hitl] [--tags a,b] [--body "markdown"]
```

- Prints the new ticket's ID.
- Omitted `--type` → `task`. Omitted `--mode` → `hitl`. Omitted `--priority` → `2`.
- Priority scale: `0` = critical/highest, `3` = low.

Example: `taskr add "Fix login redirect" --type bug --priority 1 --tags auth,web`

## Reading and validating

```bash
taskr show <id>              # full frontmatter + body + dependency context
taskr list [--status open|in_progress|closed] [--count] [--tags]
taskr check                  # detects dangling refs, broken link symmetry
```

Run `taskr check` after bulk edits or scripted changes to catch invariant violations before they compound.

## Moving tickets through their lifecycle

```bash
taskr start <id>                      # open → in_progress
taskr close <id> [--summary "text"]   # → closed, archives the ticket; --summary is optional
```

## Editing a ticket

```bash
taskr update <id> [--title "..."] [--priority 0-3] [--mode afk|hitl] [--tags a,b] [--append "markdown" | --body "markdown"]
```

To add notes, findings, or progress, use `--append`. It keeps the existing body and adds your text at the end, after a blank line. It adds no heading or date, so include your own if you want one. Use it once per command, and not together with `--body`.

⚠️ Destructive-by-default fields — passing these **replaces**, not merges:
- `--body` replaces the entire body (pass `""` to clear it)
- `--tags` replaces the entire tag list (not additive — include all tags you want kept)

### Longer text

For markdown with several lines, backticks, or `$`, pass `-` and pipe the text in, so that the shell does not change it. This works for `--append` and for `--body` on both `update` and `add`. Empty input is refused.

```bash
taskr update <id> --append - <<'EOF'
## Findings

The timeout comes from `$RETRY_MS`.
EOF
```

## Managing dependencies

Two distinct relationship types — pick the right one:

- **Blocking (directional):** `A depends-on B` means A cannot proceed until B closes.
```bash
  taskr link <dependent> <depends-on>     # A blocks on B
  taskr unlink <dependent> <depends-on>   # remove that block
  taskr prune <id>                        # clear <id>'s own dependencies AND remove <id> from every other ticket's (does NOT touch `relate` links)
```
- **Related (symmetric, non-blocking):** just a cross-reference, no ordering implied.
```bash
  taskr relate <id1> <id2> [<id3> ...]    # links every pair among the given IDs
```

## Finding what to work on

```bash
taskr ready [--mode afk]     # non-blocked tickets (open and in_progress), sorted priority then recency
taskr blocked                # tickets still waiting on open/in_progress deps
taskr dep-tree <id> [--full] # ASCII dependency tree; --full recurses through all levels
```
