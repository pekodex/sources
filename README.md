# Pekodex Sources (`sources`)

Official catalog of declarative **Pekodex v1** manga source manifests, shared theme presets, health inventory, and AI-assisted contributor tooling.

## Structure

- `sources/` — Hand-crafted concrete manifests (e.g. `mangaball.json`, `mangadex.json`), shared presets (`sources/presets/`), and auto-generated multisrc manifests (`sources/generated/{madara,mangathemesia}/`).
- `data/sources-health.json` — Reachability and theme inventory used by `pekodex generate`.
- `tools/healthcheck/` — Go healthcheck utility for auditing source reachability.
- `AGENTS.md` / `CLAUDE.md` — Contributor workflow instructions for AI coding agents.
- `.agents/skills/add-pekodex-source/` — Reusable skill guiding AI agents from a bare URL to a live-verified manifest and documentation.
- `.mcp.json` — Pre-configured MCP server entry (`pekodex mcp --sources-dir sources`).

## Quick Start

Install the official CLI from [`pekodex/go`](https://github.com/pekodex/go):

```bash
go install github.com/pekodex/go/cmd/pekodex@latest
```

Validate all manifests:

```bash
pekodex validate sources
```

Run an end-to-end live check (listing → details → chapters → pages → image HEAD):

```bash
pekodex test-live sources/mangaball.json --lang pt-BR
```

## Adding a New Source with AI

Open this repository in any MCP-compatible AI coding client (Claude Code, Cursor, Gemini CLI, etc.). `.mcp.json`, `AGENTS.md`, and `.agents/skills/add-pekodex-source` are picked up automatically — just paste a manga site URL and ask the assistant to add it as a Pekodex source.

## License

MIT — see [`LICENSE`](./LICENSE).
