# Sprint 00 — Exemplo

> Sprint retroativa: cobre o módulo `item`, entregue já implementado junto com o scaffold do projeto base, para servir de referência viva do padrão de módulo (`entity → repository → service → handler → routes → service_test`) descrito em [`../../../reference/GO_API_CONTEXT.md`](../../../reference/GO_API_CONTEXT.md).

- **Status da sprint**: ✅ Implementada
- **Escopo**: CRUD mínimo (criar, buscar por id, listar paginado) de um catálogo global `items` (sem multi-tenancy), com rotas protegidas por JWT + permissões (`item:create`, `item:list`, `item:admin`).

## Itens

| Tipo | Item | Status | Fase atual | Endpoint | Link |
|---|---|---|---|---|---|
| Feature | new-item | ✅ Implementada | Implementação (Fase 4) | `POST /api/v1/items`, `GET /api/v1/items/{id}`, `GET /api/v1/items/paginated` | [features/new-item.md](features/new-item.md) |

Nenhum `changes/` ou `fix/` nesta sprint.

## Fora desta sprint

Ao começar seu domínio real, este módulo (`app/item`, `bruno/item`, `db/schema.sql` tabela `items`, permissões `item:*`) pode ser apagado inteiro — ele existe só como referência de padrão, não como parte do produto final.
