# Análise do Estado Atual — FrontBase

> Documento de Fase 1 (Descoberta) do ciclo SDD aplicado a este repositório. Fotografia do projeto **antes** da limpeza/integração com o `iam-service`, para qualquer pessoa (ou IA) que entre depois entender o que existia, por quê, e o que mudou. Ver [01-PLANO-LIMPEZA.md](01-PLANO-LIMPEZA.md) para o que sai/fica e [02-PLANO-DESENVOLVIMENTO.md](02-PLANO-DESENVOLVIMENTO.md) para o roadmap.

## O que este projeto é hoje

`FrontBase` nasceu como **"PassadoCar Mechanics Hub"**: um SPA React para gestão de oficinas mecânicas multi-tenant (clientes, veículos, funcionários, inventário, serviços, kits). Gerado originalmente via Lovable (`vite_react_shadcn_ts`), com backend mockado/hipotético — nunca existiu integração real com um serviço de auth/tenant concreto.

**Decisão do dono do produto (2026-07-15)**: este repositório deixa de ser o app da oficina e passa a ser o **projeto-base whitelabel** para futuros sistemas web do grupo — Login + Seleção de Empresa + Dashboard + design system, integrados de verdade com o `iam-service` (Go, ver `Branchs/iam-service/docs`). Tudo que é específico do domínio "oficina mecânica" sai (ver plano de limpeza).

## Stack técnica (mantida)

React 18.3 · TypeScript 5.8 · Vite 5.4 · React Router 6.30 · TanStack Query 5.83 · Axios 1.13 · Zod 3.25 + React Hook Form 7.61 · Tailwind 3.4 + shadcn/ui + Radix · Framer Motion · Vitest 3.2 + Testing Library.

Não há repositório git inicializado neste diretório (`git status` não se aplica) — ver observação de segurança no plano de limpeza.

## Estrutura atual (antes da limpeza)

```
FrontBase/
├── docs/                          # 13 documentos, a maioria específica do domínio oficina
├── public/                        # favicon, placeholder.svg, robots.txt
├── src/
│   ├── api/                       # client.ts + auth.ts + 7 módulos de domínio (clients, vehicles, employees, inventory, services, tenants, entityBindings, vehicleBindings)
│   ├── components/
│   │   ├── AppLayout.tsx          # shell com sidebar + TenantSelector
│   │   ├── AppSidebar.tsx         # nav com itens "Cadastro"/"Estoque" (hardcoded, domínio oficina)
│   │   ├── NavLink.tsx            # wrapper genérico do NavLink do react-router
│   │   ├── PageHeader.tsx         # header de página genérico (título/ícone/busca/ação)
│   │   ├── ProtectedRoute.tsx     # gate de autenticação
│   │   ├── TenantRequiredRoute.tsx# gate de tenant selecionado
│   │   ├── TenantSelector.tsx     # combobox de troca de tenant (Global Admin)
│   │   ├── Client*.tsx            # 3 componentes específicos de cliente de oficina
│   │   └── ui/                    # ~45 componentes shadcn/ui — genéricos, biblioteca de design
│   ├── data/mockData.ts           # dados mock de oficina (clientes, veículos, etc.)
│   ├── hooks/
│   │   ├── use-mobile.tsx, use-toast.ts
│   │   └── api/                   # useAuth, useTenant, useTenants + 6 hooks de domínio (useClients, useVehicles...)
│   ├── lib/                       # utils.ts, storage.ts, errors.ts, formatters/{dates,documents,phones}.ts
│   ├── pages/
│   │   ├── Index.tsx              # Dashboard (usa mockData diretamente)
│   │   ├── LoginPage.tsx          # username/senha (modelo antigo)
│   │   ├── SelectTenantPage.tsx   # seleção de tenant (só Global Admin, client-side)
│   │   ├── NotFound.tsx
│   │   ├── cadastro/              # 9 páginas de domínio (clientes, veículos, funcionários...)
│   │   └── estoque/               # 8 páginas de domínio (produtos, alertas, busca global...)
│   ├── test/                      # setup.ts + example.test.ts (teste de exemplo, não cobre nada real)
│   └── types/                     # api.ts (genérico), auth.ts, models.ts (100% domínio oficina)
├── App.tsx                        # ~30 rotas, maioria domínio oficina
└── package.json                   # dependências genéricas, nenhuma específica de oficina
```

## Modelo de autenticação atual (a ser substituído)

Fluxo hoje (`src/api/auth.ts`, `src/hooks/api/useAuth.ts`, `src/lib/storage.ts`):

1. `POST /v1/auth/login` com `{ username, password }` → `{ access_token, refresh_token, access_token_expires_at, refresh_token_expires_at, tenant_id, is_global_admin }` — **tudo em uma única chamada**, já com tenant e flag de admin.
2. Tokens + `tenant_id` + `is_global_admin` salvos direto no `localStorage` (prefixo `passadocar_*`).
3. Todas as requisições enviam `Authorization: Bearer` **e** um header `X-Tenant-Id` fixo.
4. Global Admin escolhe outro tenant **só no cliente** (`setSelectedTenantId`, sem chamada de backend) — não existe um endpoint de troca de contexto no modelo atual.
5. Refresh: interceptor do Axios detecta `401`, chama `POST /v1/auth/refresh` com `{ refresh_token }`, recebe novo par de tokens.
6. `GET /v1/auth/me` (dados do usuário) e `GET /tenants/me` / `GET /tenants` / `GET /tenants/:id` (dados de tenant, todos tenants).

**Isso não bate com o `iam-service` real** — ver [03-INTEGRACAO-IAM-SERVICE.md](03-INTEGRACAO-IAM-SERVICE.md) para o contrato correto (login só devolve identidade; `tenant_id`/`permissions` só existem depois de um `context-switch` explícito; não existe `X-Tenant-Id` header nem `GET /tenants`).

## Design system (mantido, não mexer)

- Fonte: Inter (corpo) + Space Grotesk (`font-display`), carregadas via Google Fonts em `index.css`.
- Paleta em CSS vars HSL (`--background`, `--primary` etc.), tema claro/escuro via classe `.dark`, cor primária um vermelho (`357 94% 47%`).
- `components.json` (shadcn) com alias `@/components`, `@/lib`, `@/hooks`, base color `slate`.
- ~45 componentes em `src/components/ui/` — 100% genéricos (Radix + CVA), nenhuma dependência do domínio oficina. **Ficam intactos.**
- `AppLayout`/`AppSidebar`/`PageHeader`/`NavLink` são genéricos na forma, mas `AppSidebar` tem os itens de navegação (Cadastro/Estoque) hardcoded — precisa ser esvaziado para virar um shell reutilizável.

## Inventário de `docs/` existentes

| Arquivo | Natureza | Destino |
|---|---|---|
| `DEVELOPER_GUIDE.md`, `API_STRUCTURE.md`, `ARCHITECTURE.md` | Genéricos na estrutura, mas description exemplos/fluxos de auth do modelo antigo (tenant/username) | Reescrever, ver plano de limpeza |
| `STYLE_GUIDE.md`, `README.md`, `QUICK_START.md`, `CONTRIBUTING.md`, `CHANGELOG.md` | Majoritariamente genéricos | Revisar e manter |
| `CLIENT_MANAGEMENT_SCREENS.md`, `IMPLEMENTATION_SUMMARY.md`, `BINDING_CONTEXT_SPLIT_PROPOSAL.md`, `VEHICLE_ENTITY_BINDING_COMPARISON.md`, `VEHICLE_REGISTRATION_FLOW.md`, `PROPOSTA_TRATAMENTO_ERROS_ACESSO.md` | 100% domínio oficina (propostas/specs de cliente e veículo) | Remover |

## Testes

`src/test/setup.ts` (config Vitest + jsdom) + `src/test/example.test.ts` (teste trivial, não exercita nenhum código real do projeto). Nenhuma cobertura real hoje sobre auth, hooks ou páginas.

## O que este documento não cobre

Contrato exato do `iam-service` (endpoints, claims, envelope de erro) → [03-INTEGRACAO-IAM-SERVICE.md](03-INTEGRACAO-IAM-SERVICE.md). Lista arquivo-a-arquivo do que remove/fica → [01-PLANO-LIMPEZA.md](01-PLANO-LIMPEZA.md). Lacuna de spec encontrada (seleção de empresa) → [features/list-my-companies.md](features/list-my-companies.md).
