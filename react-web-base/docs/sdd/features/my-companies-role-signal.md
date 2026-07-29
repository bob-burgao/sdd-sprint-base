# Spec de Feature: lista completa para Global Admin em `GET /api/v1/users/me/companies`

> **✅ Implementada no iam-service (2026-07-16), Variante A** — proposta original enviada ao dono do produto do `iam-service` (ver [decision-log.md](decision-log.md) D-5/D-6), aprovada e implementada como `Branchs/iam-service/docs/features/my-companies-role-signal.md` (decision-log `D-28` daquele repositório, reabrindo parte de `D-27`). Este documento passa a ser a cópia de referência do FrontBase, sincronizada com o contrato final confirmado — ver [decision-log.md](decision-log.md) D-7 para o registro da sincronização.
>
> **Ainda não consumida pelo FrontBase** — a integração do lado do cliente é a feature companheira [select-company-pagination-filter.md](select-company-pagination-filter.md), agora desbloqueada e pronta para implementação.

- **Módulo**: IAM — Identity Access Manager
- **Fase do roadmap relacionada**: complementar a `list-my-companies.md` (já implementada) e a `find-companies-paginated.md`
- **Data da solicitação**: 2026-07-16 · **Data da implementação confirmada**: 2026-07-16

## O que mudou

`GET /api/v1/users/me/companies` deixou de devolver `200 []` "sem consultar o banco" para Global Admin (comportamento original de `list-my-companies.md`) e passou a resolver a ambiguidade no próprio servidor — que já sabia `is_global_admin` para tomar essa decisão — em vez de empurrar isso para o cliente via um segundo endpoint (`GET /companies/paginated`) e um `403` como sinal de fallback.

### Global Admin passa a receber a lista completa neste mesmo endpoint

Quando quem chama é Global Admin, `GET /users/me/companies` devolve o mesmo dataset paginado de `GET /companies/paginated` (reaproveita `Repository.FindAllPaginated` no iam-service, sem query duplicada). Usuário comum continua recebendo só as empresas vinculadas (`Repository.FindCompaniesByUserID`), agora também paginado/filtrável.

**Efeito no FrontBase**: um único endpoint resolve os dois papéis. `useCompanySelection` (`src/hooks/api/useCompany.ts`) não precisa mais do `403`-fallback nem de chamar `GET /companies/paginated` nesta tela — passa a chamar só `GET /users/me/companies` e usar a resposta diretamente. Custo de rede cai de "1 para Global Admin / 2 para usuário comum" para **1 requisição sempre, para os dois papéis**.

### Paginação e filtro (confirmados junto com a Variante A)

**Request** — parâmetros de query, todos opcionais:

| Parâmetro | Tipo | Default | Máximo | Descrição |
|---|---|---|---|---|
| `page` | int | `1` | — | mesma convenção de `GET /companies/paginated` |
| `size` | int | `10` | `100` | mesmos valores de `GET /companies/paginated` (`defaultSize`/`maxSize` em `app/company/service.go` do iam-service) |
| `search` | string | — | — | filtra por `corporate_name` **ou** `trade_name`, case-insensitive, `contains` |

**Response 200** — envelope paginado, mesmo shape de `CompanyPaginatedResponse` (já usado pelo FrontBase para `GET /companies/paginated`, `src/types/company.ts` — **nenhum tipo novo necessário**):

```json
{
  "page": 1,
  "size": 10,
  "totalPages": 5,
  "totalItems": 42,
  "data": [
    { "id": "uuid", "corporate_name": "string", "trade_name": "string ou null", "status": "active" }
  ]
}
```

`GET /api/v1/companies/paginated` também ganhou `search` (mesmo racional acima), de forma aditiva — não muda o contrato já usado pelo FrontBase (`companiesApi.listPaginated`), só passa a aceitar um parâmetro novo opcional.

## Regras de negócio

| Regra | Status |
|---|---|
| `GET /users/me/companies`: Global Admin recebe o mesmo dataset paginado de `GET /companies/paginated`; usuário comum recebe as empresas com vínculo ativo (`company_users.enabled = true`, `companies.deleted_at IS NULL`, incluindo `status = 'inactive'`) | ✅ CONFIRMADO — implementado em `app/company/service.go#ListMyCompanies` |
| `GET /users/me/companies` aceita `page`/`size`/`search` e devolve o envelope paginado (`CompanyPaginatedResponse`), para os dois papéis | ✅ CONFIRMADO |
| `search` filtra por `corporate_name` **ou** `trade_name`, case-insensitive, `contains`, em **ambos** os endpoints (`/users/me/companies` e `/companies/paginated`) | ✅ CONFIRMADO |
| Default de `size` é `10`, máximo `100` — mesmos valores de `GET /companies/paginated` | ✅ CONFIRMADO |
| `GET /companies/paginated` não muda de contrato para quem já o consome — só ganha `search`, aditivo | ✅ CONFIRMADO |
| Erros: `500 COMPANY_019` (caminho Global Admin, herdado de `find-companies-paginated.md`), `500 COMPANY_065` (caminho usuário comum, `ErrCompanyListMyCompaniesFailed`) — nenhum código novo | ✅ CONFIRMADO |
| Nenhum outro consumidor do `iam-service` (além do FrontBase) dependia do `200 []` antigo para Global Admin ou do array simples anterior neste endpoint | ✅ CONFIRMADO pelo iam-service na Fase 3 daquele repositório |

## Impacto

- **Endpoints alterados**: `GET /api/v1/users/me/companies` (Global Admin deixa de receber `200 []`; contrato de resposta passa de array simples para envelope paginado, para os dois papéis; ganha `page`/`size`/`search`); `GET /api/v1/companies/paginated` (ganha `search`, sem quebrar contrato existente)
- **Quebra contrato existente do iam-service?**: sim, já aceita e implementada lá — reabre parte de `list-my-companies.md`/decision-log `D-27` daquele repositório
- **Impacto no FrontBase**: nenhuma mudança de código ainda — ver [select-company-pagination-filter.md](select-company-pagination-filter.md) para o plano técnico de consumo deste contrato, agora desbloqueado

## Status de implementação

`✅ Implementada` no iam-service (2026-07-16). `🔴 Não consumida` no FrontBase — plano de integração em [select-company-pagination-filter.md](select-company-pagination-filter.md), pronto para a Fase 4 (Implementação) deste repositório.
