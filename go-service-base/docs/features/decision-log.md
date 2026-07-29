# Decision Log

> Registro **append-only** de decisões de negócio ou técnicas tomadas durante o desenvolvimento — principalmente as que mudam algo já especificado ou implementado, seguindo o formato de [05-decision-log.template.md](../reference/05-decision-log.template.md). Nunca editar/apagar entradas antigas; se uma decisão é revertida, criar uma nova entrada apontando para a anterior.

---

### D-1 — Módulo `item` como exemplo de padrão, não como parte do domínio real (2026-07-27)

**Contexto**: o projeto base precisa de pelo menos um módulo completo (`entity → repository → service → handler → routes → service_test` + Bruno) para que uma IA (ou pessoa) entrando no repo veja o padrão funcionando, sem amarrar o scaffold a nenhum domínio de negócio específico.

**Decisão**: incluir `app/item` (catálogo global simples, sem multi-tenancy) como módulo de referência, documentado em `sprint-00-exemplo`. Ele não representa nenhuma entidade real do produto que vai usar este base — é esperado que seja removido (código, spec, permissões `item:*`, tabela `items`) assim que o primeiro módulo de domínio real for especificado.

**Alternativas consideradas**: scaffold sem nenhum módulo de exemplo, só a infraestrutura (`cfg`, `common`, `internal`) — descartada porque deixaria o padrão de camadas só documentado em texto (`GO_API_CONTEXT.md`), sem um exemplo compilável e testável para copiar.

**Impacto**: `app/item/*`, `db/schema.sql`, `bruno/item/*`, `cfg/constants.go` (permissões `PERMISSION_ITEM_*`), `common/err_exceptions.go` (bloco `ITEM_`).
