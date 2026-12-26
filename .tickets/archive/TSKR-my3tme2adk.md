---
created: "2026-12-26T02:49:21Z"
dependencies: []
id: TSKR-my3tme2adk
links: []
mode: afk
priority: 2
status: closed
tags: []
title: Add --append to taskr update and read piped text
type: feature
updated: "2026-12-26T02:49:21Z"
---

## What to build

Let `taskr update <id>` add text to a ticket's body without replacing it, and let body text be piped in. Tracks https://github.com/ro-56/taskr/issues/5.

- **Append only**: `--append` puts the text at the end after a blank line, exactly as given, with no heading or date
- **Piped text**: `-` reads standard input, for `--append` and for `--body` on `update` and `add`

## Acceptance criteria

- [x] `taskr update <id> --append "..."` keeps the existing body and bumps `updated`
- [x] `--append` combines with the other `update` flags, except `--body`, which is refused
- [x] Empty or whitespace-only text, and a repeated `--append`, are refused
- [x] `--append` works on closed tickets, which stay closed
- [x] An empty pipe is refused; `update --body ""` still clears the body
- [x] A refused command changes nothing
- [x] README, glossary, and agent skill describe the new options

## Notes

Added `--append` to `update` and `-` (standard input) to `--append` and `--body`. The agent skill is now version 2, so installed copies need `taskr skill install` again. Simultaneous edits of one ticket are still not locked.
