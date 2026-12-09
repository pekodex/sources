---
name: add-pekodex-source
description: Transforma uma URL de site de mangá em um manifesto Pekodex v1 completo, validado, testado ao vivo e documentado usando as tools determinísticas do Pekodex MCP/CLI.
---

# Adicionar Source ao Pekodex a partir de uma URL

Use este workflow sempre que o usuário fornecer uma URL para criar uma nova source no repositório `peko`.

## Passo 1 — Diagnóstico determinístico
Execute a tool MCP `inspect_site(url)` (ou `dart run pekodex inspect <url>`).
Analise o JSON retornado:
- Se `wafDetected == true`: informe o usuário sobre o bloqueio (ex.: Cloudflare) e se há mirror acessível ou se precisa de cookies/browser.
- Se `recommendedPreset` existir (`presets/madara.json` ou `presets/mangathemesia.json`): vá direto para o Passo 2A.
- Caso contrário: use `repeatingContainers`, `paginationCandidates`, `embeddedDataSignals` e `discoveredApiPaths` para o Passo 2B.

## Passo 2A — Caminho rápido (Preset)
1. Crie `sources/<id>.json` com `"extends": "presets/<tema>.json"`, `schemaVersion: 1`, `id`, `name`, `baseUrl`, `languages`, `contentWarning`.
2. Rode `validate_manifest` e `test_manifest_live`.
3. Se alguma etapa falhar, use `probe_selector` na URL da etapa que falhou e adicione apenas o override mínimo necessário em `operations`.

## Passo 2B — Caminho customizado (HTML ou API JSON)
1. Valide os seletores/JSONPaths de cada operação com `probe_selector` antes de escrever o arquivo:
   - Listagem (`popular`/`latest`/`search`): container de itens, `url`, `title`, `thumbnailUrl`, paginação (`hasNextSelector` ou `hasNextPage`).
   - Detalhes (`details`): `title`, `synopsis`, `thumbnailUrl`, `authors`, `genres`, `status`.
   - Capítulos (`chapters`): lista de capítulos, `url`, `name`, `chapterNumber`, `dateUpload` e `pagination` se aplicável.
   - Páginas (`pages`): lista de URLs de imagem (`imageUrl`) + `imageHeaders` se houver hotlink protection.
2. Salve o manifesto em `sources/<id>.json`.

## Passo 3 — Validação, teste ao vivo e documentação
1. Rode `validate_manifest(path: "sources/<id>.json")`.
2. Rode `test_manifest_live(path: "sources/<id>.json")` e confirme `passed == true` (incluindo `imageHead` HTTP 200).
3. Gere a documentação com `dart run pekodex test-live sources/<id>.json --write-doc sources/<id>.md` (ou `generate_source_doc`).
4. Entregue ao usuário o resumo das operações verificadas e eventuais limitações (ex.: filtros opcionais ou WAF).
