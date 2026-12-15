<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/header-dark.png">
  <img alt="displacer agent skills" src="assets/header-light.png">
</picture>

# displacer agent skills

Skills that teach coding agents to use a project's services through
[displacer](https://displacer.sh) instead of starting their own. Each skill
is written once in the [Agent Skills](https://agentskills.io) format. A build
step turns it into the files Claude Code, Codex, Gemini CLI, Cursor, GitHub
Copilot, Windsurf and Cline load.

| Skill | What it teaches |
|---|---|
| [`displacer`](skills/displacer/SKILL.md) | Load the env file, say what you're doing with `displacer_need` and `displacer_done`, run your branch's code with `displacer_sync`, and never start your own database or `docker compose up`. |

The skill works best next to displacer's MCP server. `displacer init
--agents-only` in a project wires that up for each agent.

## Layout

```
skills/<name>/SKILL.md      the source: frontmatter and instructions
skills/<name>/references/   longer material the skill links to
catalog.yaml                the bundle's name, version and owner
cmd/skillgen/               the build
```

The build writes these. Don't edit them by hand.

```
.claude-plugin/             Claude Code plugin and marketplace (Codex reads the marketplace too)
.codex-plugin/              Codex plugin
gemini-extension.json       Gemini CLI extension
rules/cursor/               Cursor rules (.mdc)
rules/copilot/              Copilot instructions (.instructions.md)
rules/windsurf/             Windsurf rules
rules/cline/                Cline rules
```

`skills/` is itself the output for every agent that reads `SKILL.md`. The
plugins and the Gemini extension load it from the repository's root. The
rule files are for agents and setups that take rules instead of skills. Each
holds the skill's instructions and its reference files in one document.

## Add a skill

1. Make a folder in `skills/` named after the skill, in lowercase letters,
   digits and hyphens.
2. Write `SKILL.md` in it:

   ```markdown
   ---
   name: my-skill
   description: What the skill does and when to use it. Agents read only this
     until the skill applies, so name the files, tools and tasks that call for it.
   license: Apache-2.0
   ---

   # My skill

   Instructions for the agent.
   ```

   `name` must match the folder. `description` is at most 1024 characters.
   `license`, `compatibility`, `metadata` and `allowed-tools` are optional.
   The build refuses any other key, so the source stays a valid Agent Skill.
   Keep the body under 500 lines and put longer material in `references/`,
   linked from the body with a relative link.
3. Run `make build` and commit the source with what it generated.

`make check` fails when the generated files don't match the source, and CI
runs it on every push. `make test` does the same check as a test.

To release a change, raise `version` in `catalog.yaml`. Agents that cache
plugins and extensions by version update when it changes.

## Install

Each agent has a skills route and, where the agent has one, a rule route.
Use the skills route where you can. A skill loads only when its description
matches the task, and its references load only when needed.

The commands that copy files assume a clone of this repository:

```bash
git clone https://github.com/displacer-sh/agent-skills.git
```

### Claude Code

```bash
claude plugin marketplace add displacer-sh/agent-skills
```

```bash
claude plugin install displacer@displacer
```

In a session, `/plugin marketplace add displacer-sh/agent-skills` and
`/plugin install displacer@displacer` do the same. To install the skill
without the plugin, copy it to `~/.claude/skills/` for every project, or to
a project's `.claude/skills/`:

```bash
cp -R agent-skills/skills/displacer ~/.claude/skills/
```

### Codex

Add the marketplace and install `displacer` from `/plugins` in the Codex CLI:

```bash
codex plugin marketplace add displacer-sh/agent-skills
```

Or copy the skill to `~/.agents/skills/` for every project, or to a
project's `.agents/skills/`:

```bash
cp -R agent-skills/skills/displacer ~/.agents/skills/
```

### Gemini CLI

Install the extension, which carries the skills:

```bash
gemini extensions install https://github.com/displacer-sh/agent-skills
```

`gemini extensions update displacer` brings it up to date. Or install one
skill:

```bash
gemini skills install https://github.com/displacer-sh/agent-skills.git --path skills/displacer
```

### Cursor

Copy the skill to `~/.cursor/skills/` for every project, or to a project's
`.cursor/skills/`:

```bash
cp -R agent-skills/skills/displacer ~/.cursor/skills/
```

Or add the rule to a project. Cursor applies it when its description matches
the task:

```bash
mkdir -p .cursor/rules && cp agent-skills/rules/cursor/displacer.mdc .cursor/rules/
```

### GitHub Copilot

Copy the skill to a project's `.github/skills/`, or to `~/.copilot/skills/`
for every project. The Copilot CLI, the cloud agent and agent mode in VS Code,
Visual Studio and JetBrains load it.

```bash
mkdir -p .github/skills && cp -R agent-skills/skills/displacer .github/skills/
```

Or add the instructions to a project. Copilot applies them to every file and
leaves them out of code review:

```bash
mkdir -p .github/instructions && cp agent-skills/rules/copilot/displacer.instructions.md .github/instructions/
```

### Windsurf

Copy the skill to a project's `.windsurf/skills/` or `.agents/skills/`, or
to `~/.agents/skills/` for every project:

```bash
mkdir -p .windsurf/skills && cp -R agent-skills/skills/displacer .windsurf/skills/
```

Or add the rule, which Cascade applies when its description matches the task:

```bash
mkdir -p .windsurf/rules && cp agent-skills/rules/windsurf/displacer.md .windsurf/rules/
```

### Cline

Add the rule to a project. Cline applies it in every task there:

```bash
mkdir -p .clinerules && cp agent-skills/rules/cline/displacer.md .clinerules/
```

### Other agents

Most other agents that read `SKILL.md` look in `.agents/skills/` in a project
or `~/.agents/skills/` for every project. Copy `skills/displacer` there.

## Develop

Needs Go (the version in `go.mod`).

```bash
make build    # write every agent's files from skills/
make check    # fail if they're out of date
make test vet
```

`claude plugin validate .` checks the Claude Code plugin and marketplace.

The header images in `assets/` come from displacer's site design. Its
generator is `site/scripts/readme-header.mjs` in the displacer monorepo:

```bash
node scripts/readme-header.mjs ../../agent-skills/assets "AGENT SKILLS"
```

## License

Apache-2.0. See [LICENSE](LICENSE).
