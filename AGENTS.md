# Pekodex — Guia para Agentes de IA

Este repositório mantém a engine declarativa **Peko** e os manifestos JSON (`spec/v1/source.schema.json`) de fontes de mangá do ecossistema **Kiwi Mangá**.

## Fluxo oficial: adicionar uma nova source a partir de uma URL

Quando um usuário enviar uma URL pedindo para transformar o site em uma source do Peko, siga **sempre** esta ordem (usando as tools do servidor MCP `peko` configurado em `.mcp.json` ou os comandos equivalentes da CLI `dart run peko ...`):

1. **Inspecionar a URL (`inspect_site` / `dart run pekodex inspect <url>`)**
   - Verifique `wafDetected`, `finalUrl`, `htmlLang`, `detectedTheme`, `recommendedPreset`, `embeddedDataSignals`, `discoveredApiPaths`, `repeatingContainers` e `paginationCandidates`.
   - **Nunca** baixe páginas HTML gigantes manualmente se `inspect_site` já devolver o resumo estrutural.

2. **Escolher a estratégia**
   - **Caso A — Tema conhecido (`madara`, `mangathemesia`)**:
     - Crie um manifesto enxuto em `sources/<id>.json` usando `"extends": "presets/<tema>.json"`, preenchendo apenas `schemaVersion`, `id`, `name`, `baseUrl`, `languages` e `contentWarning`.
     - Rode `test_manifest_live` imediatamente. Adicione overrides em `operations` apenas nas etapas que falharem.
   - **Caso B — Site customizado (HTML ou JSON API)**:
     - Use `probe_selector` (`dart run pekodex probe <url> --selector ...` ou `--jsonpath ...`) para confirmar cada seletor/caminho antes de escrevê-lo no manifesto.
     - Se o site for SPA/CSR com API XHR oculta e `inspect_site` não revelar os endpoints, use um browser headless (ex.: Playwright / `agent-browser`) apenas para capturar as requisições JSON da listagem, detalhes, capítulos e páginas.
     - Consulte `spec/v1/source.schema.json`, `sources/mangaball.json` e `sources/mangadex.json` como referência de sintaxe (`coalesce`, `transforms`, `ensure`, `pagination`, `imageHeaders`).

3. **Validar estaticamente (`validate_manifest` / `dart run pekodex validate sources/<id>.json`)**
   - Corrija todos os erros até `isValid: true`.

4. **Testar ao vivo ponta a ponta (`test_manifest_live` / `dart run pekodex test-live sources/<id>.json`)**
   - Só considere a source pronta quando todas as etapas retornarem `PASS`:
     `popular` (ou `latest`) → `details` → `chapters` → `pages` → `imageHead` (HTTP 200).
   - Se `imageHead` retornar `403`/`404`, configure `imageHeaders` (geralmente `Referer: "<baseUrl>/"`) e teste novamente.

5. **Gerar a documentação da source (`generate_source_doc` / `dart run pekodex doc sources/<id>.json --out sources/<id>.md`)**
   - Salve a documentação Markdown gerada (ou use `dart run pekodex test-live sources/<id>.json --write-doc sources/<id>.md` para já incluir o resultado da última verificação ao vivo).

## Regras importantes

- **Zero código customizado por site**: toda lógica deve ficar no manifesto JSON v1. Só proponha alteração na engine `lib/` se o site exigir uma primitiva genuinamente nova.
- **IDs**: slug minúsculo (`^[a-z0-9][a-z0-9._-]*$`), ex.: `mangaball`, `pt-scan-exemplo`.
- **Paginação de capítulos**: sempre configure `chapters.pagination` se o site paginar capítulos (ex.: feeds JSON com `offset`/`limit` ou links HTML `nextUrlSelector`).
- **Qualidade**: rode `dart analyze && dart run pekodex validate sources && dart test --exclude-tags live` antes de finalizar qualquer mudança na engine.
