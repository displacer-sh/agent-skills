---
trigger: model_decision
description: Use a project's services through displacer instead of starting your own. Use when a repository has a .displacer.yaml or a .displacer/ folder, when displacer_* MCP tools are available, or before you run a database, cache, docker compose up, a dev server or tests in such a repository.
---

<!-- Generated from skills/displacer by skillgen. Edit the source, then run make build. -->

# displacer

displacer runs a Docker Compose project's services on this machine or on
container servers. A service keeps its name and ports when it moves, so
callers never reconnect somewhere new. In a git worktree, displacer runs one
shared stack (the base) and swaps in this worktree's own copies of the
services it changed (forks).

You reach displacer through its MCP tools, named `displacer_*`, or its CLI,
`displacer`. Use the tools when you have them. The CLI does the same things
from a shell.

## Rules

- Don't start your own database, cache or other service, and don't run
  `docker compose up`. The project's services already run.
- Say what you are about to do and let displacer place services. Don't pick
  machines unless the user names one.
- Put back what you asked for when you finish.

## Before a dev server or tests

1. Call `displacer_status` (or run `displacer ps`). It lists each service,
   where it runs, its localhost ports and URLs, and the env file to load.
2. Load that env file in the shell that starts the dev server or tests:

   ```bash
   set -a; . .displacer/env; set +a
   ```

   It holds `<SERVICE>_URL` and `<SERVICE>_PORT_<port>` for every service,
   pointed at this checkout's services. In a worktree it also names the
   worktree's own database.
3. For a client that doesn't speak HTTP, `displacer port db 5432` prints the
   address, such as `127.0.0.1:15432`.

## When you work on a service

Call `displacer_need` with the service and what you are doing:

| Intent | What displacer does |
|---|---|
| `edit` | Runs the service on this machine, built from this checkout (a fork in a worktree), so your changes reach it. |
| `debug` | The same as `edit`, so a debugger can attach. |
| `loadtest` | Gives the service room off this machine, so the test neither slows this machine nor disturbs teammates. |

Call `displacer_done` with the service when you finish. It puts the service
back as it was. Until then, displacer's advice leaves the service alone.

In a shell: `displacer need api edit` and `displacer done api`.

## In a git worktree

A worktree starts with no services of its own. Every name reaches the
base's copy until you fork it.

- After you edit code, call `displacer_sync` (or run `displacer sync`). It
  forks the services your branch changed and the services that call them,
  and rebuilds forks whose code moved on. Nothing does this on its own.
- Fork one service by hand with `displacer_fork`, and go back to the base's
  with `displacer_unfork`.
- Don't fork a database server to get your own data. The worktree already
  has its own database on the base's server, and `displacer_status` lists it.
  A forked service with volumes starts with empty volumes.
- A forked HTTP service gets its own hostname and a forked service with
  published ports gets its own localhost port. Read them from
  `displacer_status` or the env file. Don't hard-code the base's ports.

## Advice

`displacer_advice` lists what displacer would change and why, each with an
ID: forks a worktree needs or no longer needs, data stores to move off this
machine, services marked `prefer: remote`, and the biggest services when this
machine is short of memory. `displacer_apply` carries out items by ID, or
`["all"]`. In a shell, `displacer ps` shows the advice and
`displacer sync ID...` (or `--all`) applies it.

Ask the user before you apply advice that moves a service they didn't
mention.

## Other tools

- `displacer_logs` reads a service's recent output, wherever it runs.
- `displacer_redeploy` rebuilds and restarts a service where it runs.
- `displacer_shift` moves a service to a named machine: `local` (this
  machine), `remote` (the project's default server) or a team machine. Use it
  only when the user names a machine.
- `displacer_offline` brings every service to this machine, and
  `displacer_online` sends them back. Use them only when the user asks.

See references/cli.md (below) for the CLI commands.

## When displacer isn't running

If the tools fail because no daemon answers, tell the user. Don't fall back
to `docker compose up`. The user starts it with `displacer up` in the
repository, or `displacer daemon start`.

## displacer CLI

Run these in the repository, or in one of its git worktrees.

| Command | What it does |
|---|---|
| `displacer ps` | Show where each service runs, its addresses, the env file and the advice. |
| `displacer port SERVICE [PORT]` | Print a service's localhost address. |
| `displacer logs [SERVICE]` | Show a service's logs, or displacer's events. |
| `displacer need SERVICE edit\|debug\|loadtest` | Place a service for a task. |
| `displacer done SERVICE` | Put a service back after `need`. |
| `displacer sync` | In a worktree: fork what the branch changed and rebuild forks whose code moved on. |
| `displacer sync ID...` or `--all` | Apply advice items from `displacer ps`. |
| `displacer fork SERVICE` | In a worktree: run this worktree's own copy of a service. |
| `displacer unfork SERVICE` | In a worktree: use the base's copy again. |
| `displacer shift SERVICE NODE` | Move a service to a named machine. |
| `displacer up` | Start the project in this directory. |
| `displacer down` | Stop the project. |
| `displacer init --agents-only` | Wire this repository's coding agents to displacer's MCP server. |

The MCP server is `displacer mcp --project PATH`. To add it to Claude Code by
hand:

```bash
claude mcp add displacer -- displacer mcp --project "$PWD"
```
