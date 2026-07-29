# Sequência de Implementação

> Ordena todas as funcionalidades do projeto segundo suas dependências reais — de dado, de infraestrutura ou de padrão técnico já estabelecido por outra spec. Ao planejar um módulo novo (Fase 3 do SDD, ver [`../reference/01-GUIA-METODOLOGIA-SDD.md`](../reference/01-GUIA-METODOLOGIA-SDD.md)), acrescente aqui a posição que ele ocupa na sequência e por quê — não é preciso reescrever o documento inteiro a cada módulo novo, só adicionar a seção/linha correspondente.

## Critério usado para ordenar

Cada feature entra na sequência só depois de todas as que ela depende, onde "depender" significa um destes três tipos de dependência:

| Tipo | Exemplo |
|---|---|
| **Dado** | precisa que uma linha já exista numa tabela para poder ser lida/atualizada |
| **Identidade/autenticação** | precisa de um usuário autenticado via JWT para saber "quem está chamando" |
| **Padrão técnico reaproveitado** | reaproveita uma decisão de design já tomada em outra spec, mesmo sem depender do endpoint em si (ex: paginação via `LIMIT`/`OFFSET`/`COUNT` no SQL) |

Duas features sem dependência entre si podem, na prática, ser implementadas em qualquer ordem relativa ou em paralelo — a sequência é a ordem recomendada para uma única sessão de implementação, não uma trava rígida.

## Sequência atual

### Bloco A — Exemplo (`items`, catálogo global, sem tenant)

| # | Feature | Depende de | Por quê |
|---|---|---|---|
| 1 | [new-item.md](sprints/sprint-00-exemplo/features/new-item.md) | — | Módulo de exemplo do scaffold — estabelece o padrão de camadas (`entity → repository → service → handler → routes → service_test`) e de paginação (`LIMIT`/`OFFSET`/`COUNT` no SQL) que os módulos reais devem reaproveitar |

> Ao especificar o primeiro módulo real do domínio, abra um Bloco B aqui e decida se ele reaproveita o padrão de `new-item.md` (paginação, erros, camadas) ou se `app/item` deve ser removido antes.
