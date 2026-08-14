# go-service-base

Projeto base para um novo serviço/API em Go, desenvolvido seguindo o ciclo SDD (Spec-Driven Development). Inclui toda a infraestrutura reutilizável (config, erros, paginação, JWT/permissões, Postgres/Redis) e um módulo de exemplo (`app/item`) que demonstra o padrão de camadas adotado — copie/renomeie esse módulo como ponto de partida do primeiro módulo real, ou apague-o assim que não precisar mais dele como referência.

## Começando um projeto novo a partir deste base

1. Renomeie o módulo Go: `go.mod` (`module github.com/.../go-service-base`) e todos os imports internos (`internal/`, `app/item`, `cmd/api`) para o path real do novo repositório.
2. Atualize `CLAUDE.md` (nome do serviço, domínio, stack se divergir de Postgres).
3. Decida se `app/item` fica como referência viva ou é removido (código, `bruno/item/`, tabela `items` em `db/schema.sql`, permissões `item:*` em `cfg/constants.go`, bloco `ITEM_` em `common/err_exceptions.go`).
4. Especifique o primeiro módulo real seguindo a Fase 1 (Descoberta) do SDD — ver [`docs/reference/01-GUIA-METODOLOGIA-SDD.md`](docs/reference/01-GUIA-METODOLOGIA-SDD.md) e os prompts prontos em [`docs/reference/04-prompts-para-ia.md`](docs/reference/04-prompts-para-ia.md).

## Documentação (SDD)

### `docs/features/` — spec de cada funcionalidade implementada/planejada

- [`docs/features/sprints/00-SPRINTS.md`](docs/features/sprints/00-SPRINTS.md) — índice de sprints (qual está em andamento, convenção de pastas)
- [`docs/features/sprints/sprint-00-exemplo/features/new-item.md`](docs/features/sprints/sprint-00-exemplo/features/new-item.md) — spec do módulo de exemplo
- [`docs/features/decision-log.md`](docs/features/decision-log.md) — histórico de decisões técnicas/negócio (append-only)
- [`docs/features/implementation-sequence.md`](docs/features/implementation-sequence.md) — estado atual do código

Antes de alterar comportamento de uma feature já implementada, siga a Fase 5 (Evolução) do guia: registre a mudança no `decision-log.md` antes de editar a spec ou o código.

### `docs/reference/` — framework técnico (não é específico de nenhum domínio)

| Arquivo | Uso |
|---|---|
| `01-GUIA-METODOLOGIA-SDD.md` | ciclo de fases do SDD (Descoberta → Especificação → Planejamento → Implementação → Evolução) |
| `GO_API_CONTEXT.md` | padrão técnico de código completo e autossuficiente (menciona MongoDB como default do template; este scaffold já adaptou tudo para PostgreSQL) |
| `02-feature-spec.template.md` | template para especificar a próxima feature |
| `05-decision-log.template.md` | template de decision-log |
| `04-prompts-para-ia.md` | prompts prontos por fase do SDD |

## Modelo de dados / schema

```
db/schema.sql   → schema (roda automático no primeiro `make docker-up`)
```

Nunca editar `schema.sql` em silêncio — qualquer alteração de schema motivada por uma feature vira um novo script de migração em `db/`, registrado no `decision-log.md` da feature correspondente.

## Rodando localmente

```
cp .env.example .env
make docker-up   # sobe Postgres + Redis
make run
```

## Padrão de módulo

Cada funcionalidade de negócio vive em `app/<modulo>/`, com 5 arquivos fixos — ver [`docs/reference/GO_API_CONTEXT.md`](docs/reference/GO_API_CONTEXT.md) para o padrão completo:

```
entity.go → repository.go → service.go → handler.go → routes.go
```

Módulos implementados: `app/item` (feature `new-item`, exemplo de referência).
