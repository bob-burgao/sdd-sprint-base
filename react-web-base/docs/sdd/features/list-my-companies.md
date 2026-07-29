# Spec de Feature (proposta): `list-my-companies`

> **Este documento é uma proposta a ser levada ao dono do produto do `iam-service`, não uma spec aprovada.** Segue o template `03-templates/02-feature-spec.md` do `00-SDD-Framework`. Nasceu de um gap encontrado durante a Fase 1 (Descoberta) da integração do FrontBase com o iam-service (2026-07-15): não existe, em nenhuma spec de `docs/features/`, um endpoint que devolva "em quais empresas o usuário logado tem vínculo", necessário para a tela de Seleção de Empresa quando o usuário não é Global Admin. Ver [decision-log.md](decision-log.md) D-1.
>
> Se aprovado, deve ser copiado (ou adaptado) para `Branchs/iam-service/docs/features/list-my-companies.md` e seguir o ciclo de vida normal do SDD daquele repositório (implementação em `app/company/` ou `app/auth/`, testes, Bruno, atualização de `IAM_System_Requirements.md § 7`).

- **Módulo**: IAM — Identity Access Manager
- **Fase do roadmap relacionada**: Fase 1 — Fundação (MVP), companheira de `login.md`/`context-switch.md`
- **Data da solicitação**: 2026-07-15
- **Origem**: gap encontrado durante o planejamento de integração do FrontBase (projeto-base whitelabel) com o iam-service — a tela "Seleção de Empresa" não tem como listar as empresas do usuário comum antes de chamar `context-switch`

## O que muda

Cria um endpoint que lista as empresas às quais o usuário autenticado tem acesso — para popular a tela de seleção de empresa **antes** de um `context-switch` (que já exige saber o `company_id` de destino). Complementar a `find-companies-paginated.md` (Global Admin, todas as empresas do SaaS) e a `find-my-company.md` (empresa **já selecionada** no token) — este endpoint fecha a lacuna entre login (sem `tenant_id`) e context-switch (precisa de um `company_id`).

## Regras de negócio

| Regra                                                                                                                                                                                               | Status                                                                                                                                                                          |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Endpoint `GET /api/v1/users/me/companies`, autenticado só com `JWTAuthMiddleware` (token de identidade, sem `tenant_id` — é chamado exatamente no momento em que o token ainda não tem empresa)     | 🟡 ASSUMIDO — path e verbo sugeridos                                                                                                                                            |
| Usuário comum (não Global Admin): lista as empresas onde existe vínculo em `company_users` com `enabled = true`, excluindo empresas soft-deletadas (`companies.deleted_at IS NULL`)                 | 🟡 ASSUMIDO (confirmar) — mesmo filtro de vínculo ativo usado por `context-switch.md`                                                                                           |
| Global Admin: não depende de `company_users` (pode não ter nenhum vínculo) — listar todas as empresas ativas do SaaS, ou uma lista vazia forçando o uso de `GET /companies/paginated` já existente? | 🟡 ASSUMIDO — decisão de produto: um Global Admin deve usar a listagem paginada existente pois ele pode acessar qualquer empresa                                                |
| Resposta inclui, por empresa, o mínimo para exibir na UI de seleção: `id`, `corporate_name`, `trade_name`, `status`                                                                                 | 🟡 ASSUMIDO (confirmar) — mesmo shape resumido de `CompanyListResponse`, sem `address`                                                                                          |
| Sem paginação (lista completa) — assume-se que o número de empresas por usuário é pequeno                                                                                                           | 🟡 ASSUMIDO (confirmar) — mesmo racional de `find-my-modules.md`                                                                                                                |
| Usuário sem nenhum vínculo ativo em nenhuma empresa (e não é Global Admin) — o que a tela de seleção faz?                                                                                           | 🟡 ASSUMIDO — lista vazia é uma resposta válida (`200 []`), porém não deve levar ele a lugar nenhum, por hora informar que ele não tem vinculo com nenhuma empresa              |
| Empresas com `status = 'inactive'` (desabilitadas, não soft-deletadas) aparecem na lista?                                                                                                           | 🟡 ASSUMIDO — Listar todas as empresas, porém informar que ela está desativada, para que possa tomar decisão visual/lógico, porém só global admin podem acessar essas empresas. |

## Contrato da API (proposto)

**Request** — `GET /api/v1/users/me/companies` — sem parâmetros, header `Authorization: Bearer <token>` (token de identidade, sem `tenant_id`)

**Response 200 (proposta)**

```json
[
  {
    "id": "uuid",
    "corporate_name": "string",
    "trade_name": "string ou null",
    "status": "active"
  }
]
```

## Erros possíveis (a definir números reais no momento da implementação)

| Cenário                | HTTP | Status                                                                                     |
| ---------------------- | ---- | ------------------------------------------------------------------------------------------ |
| Token ausente/inválido | 401  | reaproveita erro genérico `ErrorUnauthorized`                                              |
| Falha de banco         | 500  | próximo código livre do prefixo `AUTH_` ou `COMPANY_`, dependendo de onde for implementado |

## Impacto

- **Entidades afetadas**: leitura de `company_users`, `companies` (e possivelmente nenhuma, para Global Admin, se a resposta for "usar o endpoint paginado existente")
- **Endpoints novos/alterados**: `GET /api/v1/users/me/companies` (novo, proposto)
- **Quebra contrato existente?**: não — endpoint novo
- **Outros módulos impactados**: nenhum; consumido apenas pelo FrontBase (tela de Seleção de Empresa) e por qualquer outro cliente futuro do IAM que precise do mesmo fluxo

## Impacto no FrontBase enquanto esta spec não é aprovada/implementada

Até esta feature existir no `iam-service`:

- A tela de Seleção de Empresa implementa o caminho de **Global Admin** de verdade, via `GET /api/v1/companies/paginated` (já existe).
- Para usuário comum, `companiesApi.listMyCompanies()` fica isolado como a única função que precisa mudar quando o endpoint real existir — a tela mostra um estado de "nenhuma empresa disponível ainda" nesse caminho, sem quebrar o restante do fluxo (login e dashboard continuam funcionais para quem só acessa uma única empresa via link direto/deep-link, se aplicável).

## Critério de aceite (a validar com o dono do produto do iam-service)

- [ ] Usuário comum com vínculo ativo em N empresas recebe as N empresas
- [ ] Usuário comum sem nenhum vínculo ativo recebe `[]` (ou o comportamento que for decidido acima)
- [ ] Empresas soft-deletadas nunca aparecem
- [ ] Definição fechada sobre o comportamento para Global Admin

## Status de implementação

`✅ Implementada` no iam-service (2026-07-16) — ver `Branchs/iam-service/docs/features/list-my-companies.md` (movida para lá, decision-log D-27 daquele repo) para o contrato final e detalhes de implementação (`app/company/`, `GET /api/v1/users/me/companies`, `COMPANY_065`).

`✅ Integrada` no FrontBase (2026-07-16, ver decision-log [D-4](decision-log.md)) — `src/api/companies.ts#listMyCompanies()` deixou de ser stub e chama o endpoint real. `useCompanySelection` (`src/hooks/api/useCompany.ts`) não precisou mudar — a estratégia de tentar `GET /companies/paginated` primeiro e cair para `listMyCompanies()` em `403` já era a forma correta de rotear entre os dois caminhos.

Este documento fica mantido como registro histórico da proposta original; a spec de fonte de verdade agora é a do iam-service.
