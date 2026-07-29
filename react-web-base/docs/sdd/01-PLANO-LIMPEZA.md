# Plano de Limpeza — FrontBase

> Lista arquivo-a-arquivo do que sai, do que fica e do que é reescrito, para transformar o "PassadoCar Mechanics Hub" no projeto-base whitelabel (Login + Seleção de Empresa + Dashboard + design system). Baseado na análise em [00-ANALISE-ATUAL.md](00-ANALISE-ATUAL.md).
>
> **Este documento é o plano — a execução (deletar/reescrever arquivos) só acontece depois de aprovação explícita**, registrada como D-2 em [decision-log.md](decision-log.md).

## ⚠️ Aviso de segurança antes de executar

Este diretório **não é um repositório git** (`git status` não funciona aqui). Deletar arquivos sem versionamento é irreversível. Recomendação antes de qualquer exclusão:

```bash
git init
git add -A
git commit -m "chore: snapshot pré-limpeza (PassadoCar Mechanics Hub completo)"
```

Isso cria um ponto de restauração caso algo precise ser recuperado depois. Sem isso, qualquer arquivo removido é definitivo.

---

## `src/api/`

| Arquivo | Ação | Motivo |
|---|---|---|
| `client.ts` | **Reescrever** | Remove header `X-Tenant-Id`, ajusta interceptor de refresh para o contrato real (`POST /auth/refresh` com `{ refreshToken }`, resposta `{ token, refreshToken, expireAt }`), lê envelope de erro `{ http_code, message, internal_code }` |
| `auth.ts` | **Reescrever** | `login`, `contextSwitch`, `refresh` conforme contrato real (ver [03-INTEGRACAO-IAM-SERVICE.md](03-INTEGRACAO-IAM-SERVICE.md)) |
| `index.ts` | **Reescrever** | Exportações passam a ser `authApi`, `usersApi`, `companiesApi` |
| `clients.ts`, `vehicles.ts`, `employees.ts`, `inventory.ts`, `services.ts`, `entityBindings.ts`, `vehicleBindings.ts` | **Remover** | 100% domínio oficina, sem equivalente no iam-service |
| `tenants.ts` | **Remover, substituir por `companies.ts`** | Modelo de tenant do mock não existe no iam-service; novo arquivo cobre `GET /companies/me`, `GET /companies/me/modules` e (Global Admin) `GET /companies/paginated` |
| `users.ts` (novo) | **Criar** | `GET /users/me` |

## `src/data/`

| Arquivo | Ação | Motivo |
|---|---|---|
| `mockData.ts` | **Remover** | Dados mock 100% domínio oficina (clientes, veículos, funcionários, inventário, serviços, kits, tenants) |

## `src/hooks/api/`

| Arquivo | Ação | Motivo |
|---|---|---|
| `useAuth.ts` | **Reescrever** | Login não retorna mais tenant/permissions; adiciona `contextSwitch` mutation; remove `setSelectedTenant`/`clearSelectedTenant` (client-side) |
| `useTenant.ts`, `useTenants.ts` | **Remover, substituir por `useCompany.ts`** | `useMyCompany` (`GET /companies/me`), `useMyModules` (`GET /companies/me/modules`); listagem "todas as empresas" (Global Admin) vira `useCompaniesPaginated` só se/quando a tela precisar |
| `useClients.ts`, `useVehicles.ts`, `useEmployees.ts`, `useInventory.ts`, `useServices.ts`, `useEntityBindings.ts`, `useVehicleBindings.ts` | **Remover** | Domínio oficina |
| `use-mobile.tsx`, `use-toast.ts` | **Manter** | Genéricos, sem relação com domínio |

## `src/lib/`

| Arquivo | Ação | Motivo |
|---|---|---|
| `utils.ts` | **Manter** | `cn()` genérico |
| `storage.ts` | **Reescrever** | Chaves `passadocar_*` → chaves neutras (ex: `authToken`, `refreshToken`, `expireAt`, `selectedCompanyId`, `user`); remove `tenant_id`/`is_global_admin` no nível de login (só existem depois do context-switch); `is_global_admin` passa a vir de `GET /users/me`, não do login |
| `errors.ts` | **Manter** | Genérico (401/403), mas passa a ler `internal_code` do envelope real de erro |
| `formatters/dates.ts` | **Manter** | Genérico |
| `formatters/documents.ts`, `formatters/phones.ts` | **Remover** | Máscaras de CPF/CNPJ/telefone específicas do cadastro de cliente de oficina |

## `src/components/`

| Arquivo | Ação | Motivo |
|---|---|---|
| `AppLayout.tsx` | **Reescrever** | Troca `TenantSelector` (tenant) por `CompanySelector` (company); mantém a estrutura de shell |
| `AppSidebar.tsx` | **Reescrever/esvaziar** | Remove os itens fixos "Cadastro"/"Estoque" (domínio oficina); vira um shell com só "Dashboard" + slot para itens futuros vindos de `company_modules` |
| `NavLink.tsx`, `PageHeader.tsx` | **Manter** | Genéricos |
| `ProtectedRoute.tsx` | **Manter** (ajuste mínimo) | Gate de autenticação, lógica não muda |
| `TenantRequiredRoute.tsx` | **Reescrever → `CompanyRequiredRoute.tsx`** | Mesmo papel (redireciona para seleção de empresa se não houver `tenant_id`/`company_id` no token), renomeado para não confundir com "tenant" |
| `TenantSelector.tsx` | **Reescrever → `CompanySelector.tsx`** | Consome a nova lista de empresas do usuário (ver gap, [features/list-my-companies.md](features/list-my-companies.md)) e chama `context-switch` de verdade, não só grava local |
| `ClientActionsMenu.tsx`, `ClientMetricsCard.tsx`, `ClientSearchInput.tsx` | **Remover** | Específicos do cadastro de clientes de oficina |
| `ui/*` (~45 arquivos) | **Manter, intocado** | Biblioteca shadcn/ui genérica — é a identidade visual/design a preservar |

## `src/pages/`

| Arquivo | Ação | Motivo |
|---|---|---|
| `LoginPage.tsx` | **Reescrever** | Troca campo `username` → `email` (contrato real usa email/password); UI/visual mantido |
| `SelectTenantPage.tsx` | **Reescrever → `SelectCompanyPage.tsx`** | Passa a listar empresas reais do usuário (ou, no gap, só o fluxo de Global Admin via `/companies/paginated` — ver plano de desenvolvimento) e chamar `context-switch` |
| `Index.tsx` (Dashboard) | **Reescrever** | Remove `mockData`; usa `GET /users/me`, `GET /companies/me`, `GET /companies/me/modules` para popular a home; mantém o visual de cards/stats, adaptado a dados reais (ou vazios) |
| `NotFound.tsx` | **Manter** | Genérico |
| `cadastro/*` (9 arquivos) | **Remover** | Telas de cadastro de oficina (clientes, veículos, funcionários, inventário, serviços, kits, empresas-legado) |
| `estoque/*` (8 arquivos) | **Remover** | Telas de estoque de oficina |

## `src/types/`

| Arquivo | Ação | Motivo |
|---|---|---|
| `api.ts` | **Manter, com nota** | `PaginatedResponse` genérico está quase certo, mas o envelope real do iam-service é `{ page, size, totalPages, totalItems, data }` — sem campo `limit`. Ajustar quando a primeira tela paginada for implementada |
| `auth.ts` | **Reescrever** | `LoginRequest { email, password }`, `LoginResponse { token, expireAt }`, `ContextSwitchResponse { token, refreshToken, expireAt }`, `Claims`-equivalente client-side se necessário |
| `models.ts` | **Remover, substituir por `company.ts`/`user.ts`** | 100% domínio oficina (`Client`, `Employee`, `Vehicle`, `InventoryItem`...); novos tipos `Company`, `CompanyModule`, `User` conforme contratos reais |

## `src/test/`

| Arquivo | Ação | Motivo |
|---|---|---|
| `setup.ts` | **Manter** | Config Vitest/jsdom genérica |
| `example.test.ts` | **Substituir** | Teste trivial sem valor; ao implementar `useAuth`/`storage.ts` novos, escrever testes reais desses módulos no lugar |

## `src/App.tsx`

**Reescrever.** Remove todas as rotas `/cadastro/*` e `/estoque/*` (17 rotas). Fica: `/login`, `/select-company`, `/` (dashboard protegido), `*` (404).

## `docs/`

| Arquivo | Ação |
|---|---|
| `CLIENT_MANAGEMENT_SCREENS.md`, `IMPLEMENTATION_SUMMARY.md`, `BINDING_CONTEXT_SPLIT_PROPOSAL.md`, `VEHICLE_ENTITY_BINDING_COMPARISON.md`, `VEHICLE_REGISTRATION_FLOW.md`, `PROPOSTA_TRATAMENTO_ERROS_ACESSO.md` | **Remover** — 100% domínio oficina |
| `DEVELOPER_GUIDE.md`, `API_STRUCTURE.md`, `ARCHITECTURE.md` | **Reescrever** — trocar exemplos de auth (username/tenant) pelos reais (email/company), remover seções de domínio oficina |
| `STYLE_GUIDE.md`, `README.md`, `QUICK_START.md`, `CONTRIBUTING.md`, `CHANGELOG.md` | **Revisar** — manter estrutura, ajustar nome do projeto e remover menções à oficina |

## `package.json` / raiz

| Item | Ação | Motivo |
|---|---|---|
| Nome do projeto (`vite_react_shadcn_ts`) | **Opcional, perguntar** | Pode virar algo como `frontbase` ou o nome definitivo do projeto-base |
| Dependências | **Manter todas** | Nenhuma é específica de oficina; todas servem ao base (axios, tanstack-query, zod, react-hook-form, framer-motion, shadcn deps) |
| `README.md` (raiz) | **Reescrever** | Referências a "PassadoCar Mechanics Hub", Lovable project ID etc. |

## Resumo quantitativo

- **Arquivos removidos**: ~38 (7 api de domínio + mockData + 8 hooks de domínio + 2 formatters + 3 componentes de cliente + 17 páginas cadastro/estoque + 1 types/models + 6 docs de domínio)
- **Arquivos reescritos**: ~14 (client, auth api/types/hooks, storage, App.tsx, AppLayout, AppSidebar, TenantSelector→CompanySelector, TenantRequiredRoute→CompanyRequiredRoute, LoginPage, SelectTenantPage→SelectCompanyPage, Index/Dashboard, 3 docs técnicos)
- **Arquivos mantidos intactos**: componentes `ui/*` (~45), `NavLink`, `PageHeader`, `ProtectedRoute`, `use-mobile`, `use-toast`, `utils.ts`, `test/setup.ts`, `formatters/dates.ts`, config (`vite.config.ts`, `tailwind.config.ts`, `tsconfig*.json`, `eslint.config.js`, `components.json`)
