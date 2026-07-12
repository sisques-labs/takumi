# Takumi

**Takumi** is an ecosystem configurator for AI coding agents. Instead of being
another chatbot that writes code, it supercharges the agents you already use
— Claude Code, Cursor, and others — with a shared skill registry, a shared
MCP server registry, and a spec-driven development workflow, all kept in
sync across agents from one project-level config.

Inspired by the Japanese concept of *takumi* — a master craftsman — this
project treats the AI agent's *ecosystem* as the craft: memory, tools, and
process matter as much as the model itself.

Takumi is **not** an AI agent. It's the layer that configures the agents you
already have.

## Key concepts

- **Agent abstraction layer** — one CLI, multiple agents. Configure once,
  Takumi writes each agent's native config format (`.claude/`, `.cursor/`, ...).
- **Skill registry** — write a reusable skill once; Takumi syncs it into
  every configured agent as a Claude Code skill, a Cursor rule, etc.
- **MCP registry** — register an MCP server once; Takumi keeps every agent's
  `mcp.json` in sync with the same desired state.
- **Spec-driven development (SDD)** — track a feature through a fixed
  lifecycle (`spec` → `plan` → `tasks` → `implement` → `done`), with each
  phase materialized as a markdown artifact your agent can read and extend.

## Requirements

- Go 1.24+

## Install

```bash
go install github.com/sisques-labs/takumi/cmd/takumi@latest
```

Or build from source:

```bash
go build -o bin/takumi ./cmd/takumi
```

## Quick start

```bash
# See which agents Takumi knows how to configure
takumi agent list

# Initialize this project for one or more agents
takumi init claude-code cursor

# Register a skill — synced into every configured agent
takumi skill add reviewer \
  --description "Reviews PRs for bugs and style issues" \
  --content "Check for correctness, security, and style before approving."

# Register an MCP server — synced into every configured agent's config
takumi mcp add github --command npx --arg -y --arg github-mcp

# Drive a feature through the spec-driven development lifecycle
takumi sdd start user-auth
takumi sdd status user-auth
takumi sdd next user-auth   # spec -> plan -> tasks -> implement -> done
takumi sdd list
```

Everything Takumi manages lives in `.takumi/` at the project root — the
source of truth — plus the native files it generates per agent (e.g.
`.claude/skills/`, `.mcp.json`, `.cursor/rules/`, `.cursor/mcp.json`).

## Project structure

```
cmd/takumi/       # CLI entrypoint
internal/
├── cli/          # cobra commands (init, agent, skill, mcp, sdd)
├── config/       # project-level config (.takumi/config.yaml)
├── agent/        # agent abstraction layer + adapters (claude-code, cursor)
├── skill/        # skill registry
├── mcp/          # MCP server registry
└── sdd/          # spec-driven development workflow
```

## Development

```bash
go build ./...
go vet ./...
go test ./...
```

## Roadmap

- [ ] Persistent memory across sessions (Engram-style)
- [ ] More agent adapters (OpenCode, Gemini CLI, Windsurf, ...)
- [ ] Model-per-phase orchestration for SDD (design vs. implementation models)
- [ ] Skill/MCP registry sharing across projects (global registry)

## License

Private — sisques-labs
