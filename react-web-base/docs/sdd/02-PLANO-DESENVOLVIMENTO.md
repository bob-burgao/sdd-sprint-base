# Plano de Desenvolvimento — FrontBase como projeto-base

> Aplica o ciclo SDD de 5 fases (`00-SDD-Framework/01-GUIA-METODOLOGIA-SDD.md`) à transformação deste repositório em base whitelabel. Cobre as 3 telas que ficam (Login, Seleção de Empresa, Dashboard) + a infraestrutura de auth compartilhada, e fecha com a regra de evolução para quando este projeto virar o ponto de partida de um novo sistema web.

## Fase 1 — Descoberta ✅ concluída

Resultado: [00-ANALISE-ATUAL.md](00-ANALISE-ATUAL.md) (estado atual), [03-INTEGRACAO-IAM-SERVICE.md](03-INTEGRACAO-IAM-SERVICE.md) (contrato real do backend), gap registrado em [features/list-my-companies.md](features/list-my-companies.md) + [decision-log.md](decision-log.md) D-1.

## Fase 2 — Especificação

### Infra de Auth (compartilhada pelas 3 telas)

| Item                                                                                       | Status                                                                                          |
| ------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------- |
| `POST /auth/login` com `{ email, password }` → `{ token, expireAt }`                       | ✅ CONFIRMADO (spec `login.md`)                                                                 |
| `POST /auth/context-switch` com `{ company_id }` → `{ token, refreshToken, expireAt }`     | ✅ CONFIRMADO (spec `context-switch.md`)                                                        |
| `POST /auth/refresh` com `{ refreshToken }` → `{ token, refreshToken, expireAt }`, rotação | ✅ CONFIRMADO (spec `refresh-token.md`)                                                         |
| Sem header `X-Tenant-Id`; contexto de empresa só via JWT                                   | ✅ CONFIRMADO                                                                                   |
| Envelope de erro `{ http_code, message, internal_code }`                                   | ✅ CONFIRMADO (`GO_API_CONTEXT.md`)                                                             |
| Comportamento quando o `refreshToken` expira/é inválido                                    | ✅ CONFIRMADO — erro único `401 AUTH_034`, cliente deve limpar sessão e redirecionar a `/login` |

### Tela: Login

| Item                                                                                                                             | Status                                                             |
| -------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------ |
| Campo `email` (não `username`) + `password`, ambos obrigatórios                                                                  | ✅ CONFIRMADO                                                      |
| Mensagem de erro genérica para qualquer falha de credencial (não distinguir "não existe" de "senha errada")                      | ✅ CONFIRMADO — reflete `AUTH_004`                                 |
| Após login bem-sucedido, navegar para Seleção de Empresa (nunca direto para o dashboard, pois o token ainda não tem `tenant_id`) | ✅ CONFIRMADO — decorre do contrato: login não devolve empresa     |
| Visual/UI (card centralizado, animação, logo)                                                                                    | ✅ CONFIRMADO — mantido como está, é identidade visual a preservar |

### Tela: Seleção de Empresa

| Item                                                                                                                           | Status                                                                                                                                                                                                                             |
| ------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Global Admin: lista via `GET /companies/paginated`, sem paginação visível na UI se a lista for pequena (paginar se necessário) | ✅ CONFIRMADO                                                                                                                                                                                                                      |
| Usuário comum: lista via `GET /users/me/companies`                                                                             | ✅ CONFIRMADO — já implementado, para mais info: `/Users/albericocolaco/Documents/PassadoCar/projeto modular whitelabel/Passado Car/Branchs/iam-service/docs/features/list-my-companies.md`                                        |
| Usuário com uma única empresa vinculada pula a tela automaticamente                                                            | ✅ CONFIRMADO — Nesse caso realizar o segundo passo de forma automática, como se o usario realizasse a escolha, sem precisar passar pela tela de lista de empresas e ir direto para home com a empresa automaticamente selecionada |
| Ao escolher uma empresa, chama `context-switch` de verdade (não só grava local)                                                | ✅ CONFIRMADO                                                                                                                                                                                                                      |
| Falha no `context-switch` (403 sem vínculo, 404 empresa não existe)                                                            | ✅ CONFIRMADO — mensagens de `AUTH_022`/`AUTH_021`, ver `03-INTEGRACAO-IAM-SERVICE.md`                                                                                                                                             |

### Tela: Dashboard (Home pós-login) ✅ concluída

| Item                                                                                             | Status                                                                                                                                                                                                                                                  |
| ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Busca `GET /users/me`, `GET /companies/me`, `GET /companies/me/modules` ao entrar                | ✅ CONFIRMADO — implementado em `src/pages/Index.tsx` via `useMe`/`useMyCompany`/`useMyModules`                                                                                                                                                        |
| Conteúdo do dashboard em si (cards, métricas)                                                    | ✅ CONFIRMADO — como projeto-base, o dashboard deve ser um shell mínimo (saudação + nome da empresa + lista de módulos assinados como cards de navegação), não replicar os cards de "Clientes/Veículos/Estoque" do app antigo, que eram fake (mockData) |
| Módulos aparecem como pontos de entrada de navegação (cada `company_modules` ativo vira um link) | 🟡 ASSUMIDO — adiado: a Home já lista os módulos como cards via `GET /companies/me/modules`, mas a sidebar (`AppSidebar`) segue com o único item fixo "Dashboard", pois este base ainda não tem nenhuma rota de destino por módulo para linkar; tornar a sidebar dinâmica quando o primeiro produto real definir essas rotas |

## Fase 3 — Planejamento técnico

Ordem de implementação (fatiada, uma camada por vez — não a tela inteira de uma vez):

1. ✅ **Tipos** (`src/types/auth.ts` reescrito, novo `src/types/company.ts`; `ApiErrorEnvelope` acrescentado em `src/types/api.ts`) — sem dependência de nada.
2. ✅ **API client** (`src/api/client.ts` reescrito — interceptors) + **API modules** (`src/api/auth.ts` reescrito com `login`/`contextSwitch`/`refresh`, novo `src/api/companies.ts` com `listPaginated`/`listMyCompanies`). `src/types/user.ts`/`src/api/users.ts` **adiados** — não fazem parte do fluxo Login → Seleção de Empresa, entram no round do Dashboard.
3. ✅ **Storage** (`src/lib/storage.ts` reescrito — novas chaves).
4. ✅ **Hooks** (`src/hooks/api/useAuth.ts` reescrito, novo `src/hooks/api/useCompany.ts` com `useContextSwitch`/`useCompanySelection`).
5. ✅ **Componentes de auth** (`ProtectedRoute` sem alteração — já compatível; novo `CompanyRequiredRoute.tsx`; novo `CompanySelector.tsx`). `TenantRequiredRoute.tsx`/`TenantSelector.tsx` **não tocados** nesta rodada — ver nota abaixo.
6. ✅ **Páginas** (`LoginPage` reescrito — campo `email`; novo `SelectCompanyPage.tsx`; `Index.tsx` reescrito como shell mínimo do Dashboard — `src/types/user.ts` e `src/api/users.ts` novos, `getMe`/`getModules` em `src/api/companies.ts`, `useMe` em `useAuth.ts`, `useMyCompany`/`useMyModules` em `useCompany.ts`). Sidebar dinâmica por módulo (item 🟡 ASSUMIDO da tabela acima) não foi feita nesta rodada — este projeto-base ainda não tem nenhuma rota de destino por módulo, então os itens não teriam para onde apontar; revisitar quando o primeiro produto real nascer a partir deste base.
7. ✅ **Shell** (`AppLayout` sem header de troca de empresa — depende de `GET /users/me`, fora de escopo; `AppSidebar` esvaziado para logo + link único "Dashboard" + "Sair", sem `cadastroItems`/`estoqueItems`/`useTenant`).
8. ✅ **Rotas** (`App.tsx` reduzido a `/login`, `/select-company` (`ProtectedRoute`), `/` (`CompanyRequiredRoute`), `*`; `TenantRequiredRoute.tsx`/`TenantSelector.tsx`/`SelectTenantPage.tsx`/`useTenant.ts`/`useTenants.ts`/`api/tenants.ts` removidos por já estarem totalmente substituídos pelos equivalentes novos).
9. ✅ **Limpeza** dos arquivos de domínio oficina — concluída em 2026-07-16, ver [decision-log.md](decision-log.md) D-2.

Cada passo deve compilar (`npx tsc --noEmit -p tsconfig.app.json` — a raiz `tsconfig.json` é solution-style e não checa nada sozinha, ver decision-log D-3) e passar lint antes do próximo.

**Nota histórica sobre os passos 1-6 vs. 7-8 (todos concluídos)**: enquanto `App.tsx`, `AppLayout.tsx` e `AppSidebar.tsx` estavam intocados, os arquivos legados que dependiam do formato antigo de `useAuth()`/`tokenStorage` (`TenantRequiredRoute.tsx`, `TenantSelector.tsx`, `SelectTenantPage.tsx`, `useTenant.ts`, `useTenants.ts`, `AppLayout.tsx`, `AppSidebar.tsx`) ficaram com erro de compilação — estado transitório esperado desta fatiada. Ver decision-log D-3. Com os passos 7-8 concluídos, `TenantRequiredRoute.tsx`/`TenantSelector.tsx`/`SelectTenantPage.tsx`/`useTenant.ts`/`useTenants.ts`/`api/tenants.ts` foram apagados (substituídos por `CompanyRequiredRoute`/`CompanySelector`/`SelectCompanyPage`/`useCompany`); `useEmployees.ts` segue com erro de compilação — é domínio oficina, fora de escopo do passo 9.

**Nota sobre o passo 9 (Limpeza, concluído em 2026-07-16)**: executado à risca conforme [01-PLANO-LIMPEZA.md](01-PLANO-LIMPEZA.md) — remoção dos ~38 arquivos de domínio oficina, `src/api/index.ts` reduzido a `authApi`/`companiesApi`/`usersApi`/`apiClient`, `PaginatedResponse` removido de `src/types/api.ts` (ficou órfão — só `CompanyPaginatedResponse` em `src/types/company.ts` é usado), docs técnicos (`DEVELOPER_GUIDE.md`/`API_STRUCTURE.md`/`ARCHITECTURE.md`/`README.md` raiz e de `docs/`) reescritos para refletir o contrato real de auth, e textos hardcoded de oficina trocados por texto neutro em `LoginPage.tsx`/`AppSidebar.tsx`/`index.html` (este último não estava na tabela original, mas continha o mesmo tipo de texto — ver decision-log D-2). `tsc --noEmit`, lint (só warnings pré-existentes em `components/ui/*`, intocado por decisão do plano) e build passaram limpos. Teste manual end-to-end (login → seleção de empresa → dashboard → logout) rodado via Playwright headless contra o iam-service real, com um usuário comum (empresa única, auto-seleção) e um Global Admin (escolha entre duas empresas) — ambos completaram o fluxo com sucesso e sem rotas mortas para `/cadastro`/`/estoque`. Esse teste expôs um bug real (fora da tabela do passo 9) em `src/api/client.ts`: o interceptor tratava qualquer 401 de `POST /auth/login` (ex: senha errada) como sessão expirada, forçando `window.location.href = '/login'` e impedindo o toast de erro de aparecer; corrigido para propagar o erro ao `onError` do `useAuth` nesses casos, sem hard redirect.

## Fase 4 — Implementação

- Seguir a ordem da Fase 3, uma camada por vez, testando manualmente no browser a cada passo (login real contra o iam-service rodando localmente, se disponível; senão, mockar a resposta HTTP no nível do Axios/MSW para validar o fluxo de estados).
- Testes automatizados: substituir `src/test/example.test.ts` por testes reais de `storage.ts` (chaves corretas, expiração) e `useAuth`/`useCompany` (mock de `Repository`/API, mesmo espírito do padrão usado no iam-service para `service_test.go`, adaptado a Testing Library + Vitest).
- Definição de pronto por tela: compila, roda `npm run test`, `npm run lint`, `npm run build`, e foi exercitada manualmente no browser (login → seleção → dashboard → logout).

## Fase 5 — Evolução (como usar esta base para um novo sistema)

Quando este repositório virar o ponto de partida de um novo produto web:

1. **Nunca reintroduzir lógica de domínio dentro de `AppLayout`/`AppSidebar`/`LoginPage`** — essas telas são o contrato do base. Novas telas de domínio vivem em `src/pages/<dominio>/`, consumindo `useAuth`/`useCompany` já prontos.
2. **Novo recurso de API**: seguir o padrão descrito no antigo `API_STRUCTURE.md` (agora revisado) — `src/api/<recurso>.ts` → `src/hooks/api/use<Recurso>.ts` → tipo em `src/types/`. Não copiar padrões do app antigo de oficina (estão todos removidos, mas serviam de exemplo de forma).
3. **Novo item de navegação**: condicionar à presença do módulo correspondente em `useMyModules()` (`GET /companies/me/modules`), não hardcodar como o `AppSidebar` antigo fazia.
4. **Mudança de contrato do iam-service**: antes de mexer no código, atualizar [03-INTEGRACAO-IAM-SERVICE.md](03-INTEGRACAO-IAM-SERVICE.md) e registrar em [decision-log.md](decision-log.md) — mesma disciplina de "Fase 5" do guia de metodologia (não editar a spec em silêncio).
5. **Nova permissão/feature restrita**: usar o array `permissions` do usuário (obtido via token/`GET /users/me` + contexto) para habilitar/desabilitar UI — quando o iam-service implementar um endpoint de "profile check" (hoje despriorizado, ver `IAM_System_Requirements.md § 6`), trocar para ele.
