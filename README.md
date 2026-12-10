<!-- pekodex:header:start -->
<div align="center">
  <img src="assets/logo.png" alt="Pekodex Sources" width="140" />

  <h1>Pekodex Sources</h1>

  <p><strong>Official catalog of declarative Pekodex v1 manga source manifests, shared theme presets, health inventory, and AI contributor tooling.</strong></p>

  <p>
    <a href="https://github.com/pekodex/sources/actions/workflows/validate.yml"><img src="https://img.shields.io/github/actions/workflow/status/pekodex/sources/validate.yml?branch=main&style=flat-square&label=Validate" alt="Validate Manifests" /></a>
    <a href="https://github.com/pekodex/spec"><img src="https://img.shields.io/badge/Pekodex-v1-2EA44F?style=flat-square" alt="Pekodex v1" /></a>
    <a href="./LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue?style=flat-square" alt="MIT License" /></a>
  </p>

  <p>
    <a href="https://github.com/pekodex/spec">Spec</a> ·
    <a href="https://github.com/pekodex/sources"><strong>Sources</strong></a> ·
    <a href="https://github.com/pekodex/go">Go</a> ·
    <a href="https://github.com/pekodex/dart">Dart</a>
  </p>
</div>
<!-- pekodex:header:end -->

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

<!-- pekodex:footer:start -->
## Ecosystem

| Repository | Description |
| --- | --- |
| [`pekodex/spec`](https://github.com/pekodex/spec) | Language-agnostic specification, JSON Schema & Golden Conformance Suite |
| [`pekodex/sources`](https://github.com/pekodex/sources) | Official catalog of declarative source manifests, presets & AI tooling |
| [`pekodex/go`](https://github.com/pekodex/go) | Official Go runtime, single-binary `pekodex` CLI & MCP server |
| [`pekodex/dart`](https://github.com/pekodex/dart) | Official pure-Dart runtime, `peko` CLI & MCP server for Flutter and Dart |

## License

MIT — see [`LICENSE`](./LICENSE).

<div align="center">
  <sub>Part of the <a href="https://github.com/pekodex"><strong>Pekodex</strong></a> ecosystem · Built for Kiwi Mangá</sub>
</div>
<!-- pekodex:footer:end -->
