# Spec de Feature: `new-item`

> Módulo de exemplo do projeto base — demonstra o padrão completo de módulo. Sirva-se dela como referência ao escrever a primeira spec real do seu domínio; depois pode apagar `app/item`, este arquivo e a sprint inteira.

- **Módulo**: item (catálogo global, sem tenant)
- **Sprint**: sprint-00-exemplo
- **Fase atual**: Implementação (Fase 4) — ✅ concluída
- **Origem**: scaffold inicial do projeto base

## O que muda

Cadastro simples de um catálogo global `items`: criar, buscar por id e listar paginado com filtros opcionais por `name` (parcial) e `code` (exato).

## Regras de negócio

| Regra | Status |
|---|---|
| `name` e `code` são obrigatórios; `name` entre 2 e 100 caracteres, `code` até 100 caracteres | ✅ CONFIRMADO |
| `code` é único no catálogo | ✅ CONFIRMADO |
| Catálogo é global — não tem `tenant_id`, não é multi-tenant | ✅ CONFIRMADO |
| Não tem soft delete nesta versão de exemplo | ✅ CONFIRMADO |

## Contrato de API

- `POST /api/v1/items` — requer JWT + (`item:create` ou `item:admin`). Body: `{ "name": string, "code": string }`. 201 com `ItemResponse`.
- `GET /api/v1/items/{id}` — requer JWT + (`item:list` ou `item:admin`). 200 com `ItemResponse` ou 404.
- `GET /api/v1/items/paginated?page=&size=&name=&code=` — requer JWT + (`item:list` ou `item:admin`). 200 com `PageableResponse[ItemResponse]`.
- `GET /api/v1/items/health` — sem autenticação.

## Erros possíveis

| Código | Situação |
|---|---|
| `ITEM_001` | Campo obrigatório ausente/inválido |
| `ITEM_002` | `code` já cadastrado |
| `ITEM_003` | Falha ao persistir (banco) |
| `ITEM_004` | `id` ausente na rota de busca |
| `ITEM_005` | Item não encontrado |
| `ITEM_006` | Falha ao buscar (banco) |
| `ITEM_007` | Falha ao listar (banco) |

## Critério de aceite

- [x] Criar item com `name`/`code` válidos retorna 201 com o item criado
- [x] Criar item com `code` já existente retorna 409 (`ITEM_002`)
- [x] Buscar item inexistente retorna 404 (`ITEM_005`)
- [x] Listar paginado aplica `page`/`size` com defaults 1/10 e teto 100
- [x] Listar paginado filtra por `name` (parcial, case-insensitive) e `code` (exato)

## Status de implementação

✅ Implementada — `app/item/*.go`, `db/schema.sql` (tabela `items`), `bruno/item/*.bru`, rota registrada em `internal/server/router.go`.
