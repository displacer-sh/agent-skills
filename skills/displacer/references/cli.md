# displacer CLI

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
