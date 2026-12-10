# NovelCool (`novelcool`)

- **Base URL:** `https://www.novelcool.com`
- **Mirrors:** `https://br.novelcool.com`, `https://es.novelcool.com`, `https://fr.novelcool.com`, `https://de.novelcool.com`, `https://it.novelcool.com`, `https://ru.novelcool.com`
- **Idiomas:** en, pt-BR, es, fr, de, it, ru
- **Classificação:** `MIXED`
- **Rate limit:** 3.0 req/s

## Operações suportadas

| Operação | Método | Tipo | Paginação |
| --- | --- | --- | --- |
| `popular` | GET | `html` | - |
| `latest` | GET | `html` | - |
| `search` | GET | `html` | manual |
| `details` | GET | `html` | - |
| `chapters` | GET | `html` | - |
| `pages` | GET | `html` | auto (max 30) |

## Headers de imagem

- *****: `Referer: https://www.novelcool.com/`

## Última verificação ao vivo

Status geral: **PASSOU**

| Etapa | Status | Tempo | Resumo |
| --- | --- | --- | --- |
| `popular` | OK | 1277ms | 19 item(s), hasNextPage=false |
| `details` | OK | 1607ms | title="13 Nights Of Vengeful Spirits", status=completed, genres=6 |
| `chapters` | OK | 878ms | 42 chapter(s) |
| `pages` | OK | 1551ms | 21 page(s) |
| `imageHead` | OK | 1151ms | HTTP 200 |
