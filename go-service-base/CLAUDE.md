# go-service-base — Contexto para IA

> Resumo técnico carregado automaticamente em toda sessão — evita reler `docs/reference/GO_API_CONTEXT.md` inteiro a cada tarefa. Para o método de trabalho (fases, como perguntar, quando parar), ver [docs/reference/01-GUIA-METODOLOGIA-SDD.md](docs/reference/01-GUIA-METODOLOGIA-SDD.md). Para prompts prontos por fase, ver [docs/reference/04-prompts-para-ia.md](docs/reference/04-prompts-para-ia.md).

## O que é este projeto

**Projeto base** para um novo serviço/API em Go, seguindo **SDD (Spec-Driven Development)**: a spec em `docs/features/sprints/<sprint>/{features,changes,fix}/*.md` é a fonte de verdade — código nunca é escrito antes da spec correspondente existir e ser aprovada. Ao começar um projeto real a partir deste scaffold, o primeiro passo é atualizar este `CLAUDE.md` (nome do serviço, domínio, stack se divergir) e decidir se o módulo de exemplo `app/item` fica como referência ou é removido.

## Convenção de sprints

Specs de feature/change/fix vivem em `docs/features/sprints/sprint-<NN>-<slug>/{features,changes,fix}/<item>.md`, agrupando o trabalho por lote (ad hoc, não por calendário). `docs/features/decision-log.md` e `docs/features/implementation-sequence.md` ficam **fora** de qualquer sprint (índices cross-sprint, append-only). Ver [docs/features/sprints/00-SPRINTS.md](docs/features/sprints/00-SPRINTS.md) para o índice de sprints e qual está em andamento — sempre checar ali antes de criar uma spec nova, para saber em qual pasta salvá-la (ou se uma sprint nova precisa ser aberta).

## Regra inegociável

**Nunca implementar código sem que a spec da feature já exista em `docs/features/sprints/<sprint-atual>/features/<feature>.md` (ou `changes/`/`fix/`, conforme o tipo) e tenha sido aprovada pelo usuário.** Se uma regra de negócio necessária não estiver `✅ CONFIRMADO` na spec, **parar e perguntar** — nunca assumir. Ver seção "Convenção de status" do guia de metodologia.

**Nunca executar comando git (commit, push, reset, checkout, clean, branch -D etc.) neste repositório sem permissão explícita do usuário para aquela ação específica.**

## Stack

Go 1.24+ · `gofiber/fiber/v2` · `lib/pq` (Postgres, `database/sql`) · `redis/go-redis/v9` · `golang-jwt/jwt/v5` · `golang.org/x/crypto/bcrypt` · `caarlos0/env` + `joho/godotenv` · `rs/zerolog` · `google/uuid`.

Este scaffold é **relacional (SQL/Postgres)**. `docs/reference/GO_API_CONTEXT.md` é o guia técnico genérico (menciona MongoDB como padrão alternativo) — o padrão realmente adotado aqui é Postgres via `internal/database/postgres/`. Se o projeto concreto precisar de Mongo em vez de Postgres, ajustar `internal/database/`, `cfg/config_env.go` e esta seção antes de implementar o primeiro módulo real.

## Estrutura já existente — não recriar

`cfg/`, `common/`, `internal/database/postgres/`, `internal/cache/redis/`, `internal/runtime/`, `internal/server/` (incluindo `middleware/auth.go` com `JWTAuthMiddleware`, `GetLoggedUser`, `RequireAnyPermission`, `RequireGlobalAdmin`) já existem e devem ser reaproveitados, não regerados.

## Padrão de uma feature nova em `app/<modulo>/`

Ordem de implementação: `entity.go` (structs/DTOs) → `repository.go` (interface + impl Postgres) → `service.go` (regra de negócio) → `handler.go` (HTTP) → `routes.go` (wiring) → `service_test.go`. `app/item` é o exemplo de referência deste padrão (ver `docs/features/sprints/sprint-00-exemplo/features/new-item.md`).

- Se a feature pertence a um módulo já existente, **reaproveitar o mesmo `Service`/`Repository` interface**, adicionando métodos — não criar um novo pacote.
- Testes: mock de `Repository` em memória (ver padrão em `app/item/service_test.go`), cobertura de `service.go` ≥ 90%.
- Toda rota nova precisa de artefato Bruno em `bruno/<modulo>/` (happy path + principais erros) e, se o módulo ainda não estiver registrado, `internal/server/router.go` precisa de `<modulo>.RegisterRoutes(...)`.

## Convenção de erros

`common/err_exceptions.go` — um bloco `var (...)` por módulo/feature, comentado com o prefixo e a spec de origem. Prefixo por módulo (ex: `ITEM_`, e o próprio módulo novo escolhe o seu), numeração **sequencial e contígua** a partir do próximo código livre do prefixo — sempre conferir o último número usado antes de adicionar um novo erro, nunca reutilizar.

## Documentação a manter atualizada ao concluir uma feature

1. `docs/features/sprints/<sprint-atual>/features/<feature>.md` → seção "Status de implementação" (`🔶 Planejada` → `✅ Implementada`, com onde/como)
2. `docs/features/implementation-sequence.md` → nota "estado atual do código" / novo bloco, se aplicável
3. `docs/features/decision-log.md` → só se uma decisão nova/pendência foi resolvida durante a implementação
4. `docs/features/sprints/<sprint-atual>/00-PLANEJAMENTO.md` (tabela de itens) e, se a sprint inteira chegou a um status terminal, `docs/features/sprints/00-SPRINTS.md`

## Consumo de tokens

- Carregar só a spec da feature em questão + `GO_API_CONTEXT.md` (ou, com este `CLAUDE.md` já carregado, muitas vezes nem isso). Não reler `01-GUIA-METODOLOGIA-SDD.md` inteiro por tarefa — ele já está resumido aqui.
- Uma feature por vez, fatiada (`entity → repository → service → handler → routes → test`), não o módulo inteiro de uma vez.
- Preferir diffs pontuais (Edit) a reescrita de arquivo inteiro (Write), exceto para arquivos novos.
