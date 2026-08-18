# Decision Log

> Registro **append-only** de decisões de negócio ou técnicas tomadas durante o desenvolvimento — principalmente as que mudam algo já especificado ou implementado, seguindo o formato de [05-decision-log.template.md](../reference/05-decision-log.template.md). Nunca editar/apagar entradas antigas; se uma decisão é revertida, criar uma nova entrada apontando para a anterior.

---

### D-1 — Módulo `item` como exemplo de padrão, não como parte do domínio real (2026-07-27)

**Contexto**: o projeto base precisa de pelo menos um módulo completo (`entity → repository → service → handler → routes → service_test` + Bruno) para que uma IA (ou pessoa) entrando no repo veja o padrão funcionando, sem amarrar o scaffold a nenhum domínio de negócio específico.

**Decisão**: incluir `app/item` (catálogo global simples, sem multi-tenancy) como módulo de referência, documentado em `sprint-00-exemplo`. Ele não representa nenhuma entidade real do produto que vai usar este base — é esperado que seja removido (código, spec, permissões `item:*`, tabela `items`) assim que o primeiro módulo de domínio real for especificado.

**Alternativas consideradas**: scaffold sem nenhum módulo de exemplo, só a infraestrutura (`cfg`, `common`, `internal`) — descartada porque deixaria o padrão de camadas só documentado em texto (`GO_API_CONTEXT.md`), sem um exemplo compilável e testável para copiar.

**Impacto**: `app/item/*`, `db/schema.sql`, `bruno/item/*`, `cfg/constants.go` (permissões `PERMISSION_ITEM_*`), `common/err_exceptions.go` (bloco `ITEM_`).

---

### D-2 — `RequireInternalServiceKey`: mecanismo padrão de chamada serviço-a-serviço, substitui `ClientSecrets` (2026-08-14)

**Contexto**: `ClientSecrets`/`CLIENT_SECRETS` existia no scaffold desde sempre como campo de config, mas nunca teve middleware correspondente — nenhum serviço do sistema chegou a implementá-lo. A investigação de impacto cross-módulo da Fase 2 de `repair-order-service` (2026-08-13/14) expôs a necessidade real: `repair-order-service` precisa validar sincronamente, por leitura, que `customer_id` (em `customer-service`), `vehicle_id` (em `car-service`) e `technician_id` (em `iam-service`) existem antes de criar uma OS — chamada servidor-a-servidor, sem usuário final na ponta. Levantamento encontrou um mecanismo já funcional e testado em produção de código, só que implementado ad hoc: `audit-service` (`POST /api/v1/audit-logs`) já usa header `X-Internal-Api-Key` comparado contra uma env var própria (`AUDIT_INTERNAL_API_KEY`).

**Decisão**: formalizar esse padrão no scaffold, generalizando o nome (deixa de ser específico do `audit-service`): `cfg.Environment.InternalServiceAPIKey` (env `INTERNAL_SERVICE_API_KEY`) + `middleware.RequireInternalServiceKey(config)` em `internal/server/middleware/auth.go`, comparando o header `X-Internal-Api-Key`. Segredo **único, compartilhado por toda a plataforma** (mesmo valor em todo serviço que participa de chamada interna) — não é um segredo por par de serviços. Escopo de uso explicitamente restrito a **leitura/validação** entre serviços (ex.: confirmar que um ID referenciado existe) — nunca para expor escrita cross-serviço; toda escrita continua exigindo JWT de usuário real ou permanece interna ao próprio serviço. Campo `ClientSecrets`/`CLIENT_SECRETS` é removido do template (nunca teve implementação, e o novo mecanismo o substitui por completo).

**Alternativas consideradas**: segredo por par de serviços (`repair-order→customer`, `repair-order→car`, etc.) — descartada, mais granular mas mais chave para gerenciar sem ganho justificado neste momento; JWT de serviço emitido pelo `iam-service` ou assinatura HMAC por requisição — descartadas, mais esforço de design/implementação sem necessidade demonstrada; manter `ClientSecrets` como estava — descartada, campo nunca implementado, sem middleware correspondente, gerava confusão sobre se o mecanismo já existia.

**Impacto**: `cfg/config_env.go` (`InternalServiceAPIKey` substitui `ClientSecrets`), `internal/server/middleware/auth.go` (`RequireInternalServiceKey` novo), `.env`/`.env.example` (`INTERNAL_SERVICE_API_KEY` substitui `CLIENT_SECRETS`), `docs/reference/GO_API_CONTEXT.md` (template atualizado, ver cópia central `00-SDD-Framework/02-tech-stack/GO_API_CONTEXT.md`). Implementação real nos serviços existentes fica restrita, por ora, a `car-service` (callee) e `repair-order-service` (caller) — ver decision-logs desses projetos; `customer-service`/`iam-service` ganham o mesmo middleware quando a validação síncrona de `customer_id`/`technician_id` do `repair-order-service` for implementada.

**Implementado** (2026-08-17): `cfg/config_env.go` (`InternalServiceAPIKey`), `internal/server/middleware/auth.go` (`RequireInternalServiceKey`), `.env.example` (`INTERNAL_SERVICE_API_KEY`) — código do mecanismo em si escrito no scaffold; consumo por cada serviço segue pendente conforme já registrado no Impacto acima.

---

### D-3 — Rota protegida por `RequireInternalServiceKey` não entra no `api-gateway-service`; reaproveita o mesmo `Service` da rota pública equivalente (2026-08-14)

**Contexto**: ao desenhar o primeiro conjunto real de rotas internas (validação síncrona de `vehicle_id`/`customer_id`/`billing_mode`/`technician_id` para `repair-order-service`, ver decision-logs de `car-service` D-21, `customer-service` D-12, `catalog-service` D-15), confirmado com o dono do produto que este é o padrão a documentar para **toda** comunicação interna serviço-a-serviço da plataforma, não só para este caso específico.

**Decisão**:
1. **Nunca registrar rota interna no `api-gateway-service`/`api-gateway-service-v2`** — o gateway só expõe rotas para o front/cliente externo. Uma rota protegida por `RequireInternalServiceKey` é alcançada por chamada direta serviço-a-serviço (rede interna/DNS interno), nunca via gateway.
2. **Reaproveitar o mesmo `Service` (regra de negócio) já usado pela rota pública equivalente** — uma rota interna nova não duplica lógica: só expõe uma "porta" (rota HTTP) adicional, atrás de `RequireInternalServiceKey` em vez de `JWTAuthMiddleware`, chamando o mesmo método de `Service` (ou um método novo do mesmo `Service`, se a forma de resposta precisar ser mais enxuta) que a rota pública já usa.
3. Convenção de path sugerida (não obrigatória, cada serviço pode ajustar): prefixo `/internal/v1/...` para deixar visualmente óbvio, no próprio `routes.go`, que aquela rota nunca deveria ir para o gateway.

**Alternativas consideradas**: registrar rota interna no gateway com uma camada de auth diferenciada — descartada, aumenta a superfície de exposição pública sem necessidade (rota interna não precisa nunca ser alcançável de fora da rede da plataforma); duplicar a lógica de negócio num handler/service separado só para a rota interna — descartada, viola reaproveitamento e cria duas fontes de verdade para a mesma regra.

**Impacto**: nenhum arquivo do scaffold em si (é uma convenção de uso, não um artefato de código novo) — documentado aqui para ser referenciado por toda rota interna futura.

