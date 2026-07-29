# 🏛️ Arquitetura do Projeto

Este documento descreve a arquitetura técnica do FrontBase, o projeto-base whitelabel.

## 📋 Índice

1. [Visão Geral](#visão-geral)
2. [Arquitetura de Alto Nível](#arquitetura-de-alto-nível)
3. [Camadas da Aplicação](#camadas-da-aplicação)
4. [Fluxo de Dados](#fluxo-de-dados)
5. [Gerenciamento de Estado](#gerenciamento-de-estado)
6. [Autenticação e Segurança](#autenticação-e-segurança)
7. [Performance e Otimizações](#performance-e-otimizações)
8. [Decisões Arquiteturais](#decisões-arquiteturais)

---

## Visão Geral

O FrontBase é uma **Single Page Application (SPA)** construída com React que se comunica com o `iam-service` (API REST backend). A arquitetura foi projetada para ser:

- **Escalável**: base de partida para múltiplos produtos, sem lógica de domínio embutida
- **Manutenível**: código organizado e testável
- **Performática**: cache inteligente e otimizações
- **Segura**: autenticação robusta e proteção de dados

### Princípios Arquiteturais

1. **Separation of Concerns**: Cada camada tem responsabilidade única
2. **DRY (Don't Repeat Yourself)**: Reutilização de código
3. **SOLID**: Princípios de design orientado a objetos
4. **Composition over Inheritance**: Componentes compostos
5. **Convention over Configuration**: Padrões consistentes

---

## Arquitetura de Alto Nível

```
┌─────────────────────────────────────────────────────────────┐
│                         Browser                              │
│                                                              │
│  ┌────────────────────────────────────────────────────────┐ │
│  │              React Application (SPA)                    │ │
│  │                                                          │ │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐ │ │
│  │  │              │  │              │  │              │ │ │
│  │  │  Presentation│─▶│   Business   │─▶│     Data     │ │ │
│  │  │    Layer     │  │    Logic     │  │    Layer     │ │ │
│  │  │              │  │              │  │              │ │ │
│  │  │  (UI/Pages)  │  │   (Hooks)    │  │  (API/Cache) │ │ │
│  │  │              │  │              │  │              │ │ │
│  │  └──────────────┘  └──────────────┘  └──────────────┘ │ │
│  │                                                          │ │
│  └────────────────────────────────────────────────────────┘ │
│                                                              │
└──────────────────────────┬───────────────────────────────────┘
                           │
                           │ HTTPS (REST API)
                           │
┌──────────────────────────▼───────────────────────────────────┐
│                      iam-service                             │
│                                                              │
│  ┌────────────┐  ┌────────────┐  ┌────────────┐           │
│  │            │  │            │  │            │           │
│  │   API      │─▶│  Business  │─▶│  Database  │           │
│  │  Gateway   │  │   Logic    │  │            │           │
│  │            │  │            │  │            │           │
│  └────────────┘  └────────────┘  └────────────┘           │
│                                                              │
└──────────────────────────────────────────────────────────────┘
```

---

## Camadas da Aplicação

### 1. Presentation Layer (Camada de Apresentação)

**Responsabilidade**: Interface do usuário e interações

**Componentes**:
- `src/pages/` - Páginas da aplicação (Login, Seleção de Empresa, Dashboard)
- `src/components/` - Componentes reutilizáveis (shell, seletor de empresa)
- `src/components/ui/` - Biblioteca de componentes base (shadcn/ui)

**Tecnologias**:
- React 18 (Function Components + Hooks)
- Tailwind CSS para estilização
- shadcn/ui para componentes
- Framer Motion para animações

**Exemplo**:
```tsx
// src/pages/SelectCompanyPage.tsx
export default function SelectCompanyPage() {
  const { data: companies, isLoading } = useCompanySelection();

  return (
    <AppLayout>
      <PageHeader title="Selecione a empresa" />
      <CompanySelector companies={companies} loading={isLoading} />
    </AppLayout>
  );
}
```

### 2. Business Logic Layer (Camada de Lógica de Negócio)

**Responsabilidade**: Lógica de negócio e gerenciamento de estado

**Componentes**:
- `src/hooks/api/` - Hooks customizados para API (`useAuth`, `useCompany`)
- `src/hooks/` - Hooks utilitários
- `src/lib/` - Funções auxiliares

**Tecnologias**:
- Custom React Hooks
- TanStack Query para gerenciamento de estado assíncrono
- React Hook Form para formulários
- Zod para validação

**Exemplo**:
```tsx
// src/hooks/api/useCompany.ts
export const useContextSwitch = () => {
  return useMutation({
    mutationFn: (companyId: string) => authApi.contextSwitch(companyId),
    onSuccess: ({ token, refreshToken, expireAt }) => {
      tokenStorage.setToken(token, expireAt);
      tokenStorage.setRefreshToken(refreshToken);
    },
  });
};

export const useMyCompany = () => {
  return useQuery({
    queryKey: ['companies', 'me'],
    queryFn: () => companiesApi.me(),
  });
};
```

### 3. Data Layer (Camada de Dados)

**Responsabilidade**: Comunicação com o `iam-service` e cache

**Componentes**:
- `src/api/` - Clientes da API (`auth`, `companies`, `users`)
- `src/types/` - Definições de tipos
- `src/lib/storage.ts` - Gerenciamento de localStorage

**Tecnologias**:
- Axios para HTTP requests
- TanStack Query para cache
- TypeScript para tipagem forte

**Exemplo**:
```tsx
// src/api/companies.ts
export const companiesApi = {
  me: (): Promise<Company> => {
    return apiClient.get<Company>('/v1/companies/me');
  },

  myModules: (): Promise<CompanyModule[]> => {
    return apiClient.get<CompanyModule[]>('/v1/companies/me/modules');
  },
};
```

---

## Fluxo de Dados

### Fluxo: Carregar Empresa Atual (Dashboard)

```
┌─────────────┐
│   User      │
│   Action    │
└──────┬──────┘
       │
       │ 1. Abre dashboard
       ▼
┌─────────────────┐
│   Index (page)  │
└──────┬──────────┘
       │
       │ 2. Chama hook
       ▼
┌─────────────────┐
│ useMyCompany()  │
└──────┬──────────┘
       │
       │ 3. useQuery
       ▼
┌─────────────────┐
│  TanStack Query │
│    (Cache)      │
└──────┬──────────┘
       │
       │ 4. Verifica cache
       │
       ├─── Se existe → Retorna cache
       │
       └─── Se não existe
            │
            ▼
       ┌─────────────────┐
       │  companiesApi   │
       │    .me()        │
       └──────┬──────────┘
              │
              │ 5. GET /v1/companies/me
              ▼
       ┌─────────────────┐
       │  iam-service    │
       └──────┬──────────┘
              │
              │ 6. Retorna dados
              ▼
       ┌─────────────────┐
       │  TanStack Query │
       │  (Atualiza cache)│
       └──────┬──────────┘
              │
              │ 7. Retorna dados
              ▼
       ┌─────────────────┐
       │ useMyCompany()  │
       └──────┬──────────┘
              │
              │ 8. Retorna hook result
              ▼
       ┌─────────────────┐
       │   Index (page)  │
       │   Re-render     │
       └─────────────────┘
```

### Fluxo: Selecionar Empresa (context-switch)

```
User escolhe empresa na lista
       │
       ▼
contextSwitch(companyId) é chamado
       │
       ▼
useMutation (TanStack Query)
       │
       ▼
POST /auth/context-switch { company_id } (Axios)
       │
       ▼
iam-service valida vínculo e emite token completo
       │
       ▼
Retorna { token, refreshToken, expireAt }
       │
       ▼
onSuccess callback
       │
       ├─── Salva token/refreshToken/selectedCompanyId no storage
       ├─── Invalida cache ['companies']
       └─── Navega para o dashboard
```

---

## Gerenciamento de Estado

### Estado Local (Component State)

Usado para estado UI simples:

```tsx
const [isOpen, setIsOpen] = useState(false);
const [activeTab, setActiveTab] = useState('info');
```

**Quando usar**: Estado que só afeta um componente específico

### Estado de Servidor (TanStack Query)

Usado para dados do backend:

```tsx
const { data, isLoading, error } = useQuery({
  queryKey: ['companies', 'me'],
  queryFn: companiesApi.me,
});
```

**Quando usar**: Qualquer dado que vem da API

### Estado Global (Context API)

Usado para dados compartilhados:

```tsx
const { user, isAuthenticated } = useAuth();
```

**Quando usar**: Autenticação, tema, configurações globais

### Cache Strategy

```typescript
// Configuração global
const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 1000 * 60 * 5,    // 5 minutos
      retry: 1,
      refetchOnWindowFocus: false,
    },
  },
});
```

**Invalidação de Cache**:
- Após o `context-switch` (empresa muda)
- Manual quando necessário
- Automática após staleTime

---

## Autenticação e Segurança

O contrato completo está em [docs/sdd/03-INTEGRACAO-IAM-SERVICE.md](sdd/03-INTEGRACAO-IAM-SERVICE.md).

### Fluxo de Autenticação

```
┌──────────────────────────────────────────────────────┐
│                    Login Flow                         │
└──────────────────────────────────────────────────────┘

1. User entra email/senha
   ↓
2. POST /api/v1/auth/login { email, password }
   ↓
3. iam-service valida
   ↓
4. Retorna token de IDENTIDADE:
   { token, expireAt }
   (sem tenant_id, sem permissions, sem refreshToken)
   ↓
5. Armazena no localStorage:
   - authToken
   - authTokenExpireAt
   ↓
6. Redireciona para /select-company
   ↓
7. Usuário escolhe empresa → POST /auth/context-switch { company_id }
   ↓
8. Retorna token COMPLETO { token, refreshToken, expireAt }
   (tenant_id + permissions nas claims)
   ↓
9. Armazena refreshToken e selectedCompanyId
   ↓
10. Redireciona para dashboard
```

### Request Interceptor

```typescript
// Adiciona automaticamente em todas as requests
client.interceptors.request.use((config) => {
  const token = tokenStorage.getToken();

  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }

  // Não existe header X-Tenant-Id — o contexto de empresa vive dentro do JWT.

  return config;
});
```

### Response Interceptor (Refresh Token)

```typescript
client.interceptors.response.use(
  (response) => response,
  async (error) => {
    if (error.response?.status === 401) {
      const refreshToken = tokenStorage.getRefreshToken();

      if (refreshToken) {
        // POST /auth/refresh { refreshToken } — sem Authorization header
        const { token, refreshToken: newRefreshToken, expireAt } =
          await authApi.refresh(refreshToken);

        tokenStorage.setToken(token, expireAt);
        tokenStorage.setRefreshToken(newRefreshToken); // rotação: o antigo deixa de valer

        return client(originalRequest);
      }
    }

    return Promise.reject(error);
  }
);
```

### Proteção de Rotas

```tsx
<Route 
  path="/" 
  element={
    <ProtectedRoute>
      <CompanyRequiredRoute>
        <Index />
      </CompanyRequiredRoute>
    </ProtectedRoute>
  } 
/>
```

---

## Performance e Otimizações

### 1. Code Splitting

```tsx
// Lazy loading de rotas
const Index = lazy(() => import('./pages/Index'));

<Suspense fallback={<Loading />}>
  <Index />
</Suspense>
```

### 2. Memoization

```tsx
// useMemo para cálculos pesados
const activeModules = useMemo(() => {
  return modules.filter((module) => module.status === 'active');
}, [modules]);

// useCallback para funções
const handleClick = useCallback(() => {
  // ...
}, [dependencies]);
```

### 3. Cache Inteligente (TanStack Query)

- Dados em cache por 5 minutos (staleTime)
- Invalidação automática após mutações (ex: `context-switch`)
- Prefetching de dados antecipadamente

### 4. Lazy Images

```tsx
<img 
  loading="lazy" 
  src={imageUrl} 
  alt="..." 
/>
```

---

## Decisões Arquiteturais

### Por que React Query (TanStack Query)?

**Problema**: Gerenciar estado assíncrono é complexo

**Solução**: React Query oferece:
- Cache automático
- Sincronização de dados
- Invalidação inteligente
- Estados de loading/error padronizados
- Retry automático

**Alternativas consideradas**: Redux Toolkit, SWR, Apollo Client

### Por que shadcn/ui?

**Problema**: Criar componentes acessíveis do zero é trabalhoso

**Solução**: shadcn/ui oferece:
- Componentes prontos e customizáveis
- Acessibilidade built-in (Radix UI)
- Integração perfeita com Tailwind
- Código copiado para o projeto (não é dependência)

**Alternativas consideradas**: Material-UI, Chakra UI, Ant Design

### Por que Vite?

**Problema**: Create React App é lento

**Solução**: Vite oferece:
- HMR instantâneo
- Build rápido
- Suporte nativo a TypeScript
- Configuração simples

**Alternativas consideradas**: Create React App, Next.js (não precisa SSR)

### Por que TypeScript?

**Problema**: JavaScript não tem tipagem estática

**Solução**: TypeScript oferece:
- Type safety
- Autocomplete melhor
- Refactoring mais seguro
- Documentação via tipos

**Alternativas consideradas**: JavaScript puro (rejeitado)

### Por que "context-switch" separado do login?

**Motivo**: Contrato real do `iam-service` — o token de login é só de identidade, sem empresa/permissões. Um usuário pode ter vínculo com múltiplas empresas, então a escolha é um passo explícito e auditável, separado da autenticação. Ver [docs/sdd/03-INTEGRACAO-IAM-SERVICE.md](sdd/03-INTEGRACAO-IAM-SERVICE.md) para o racional completo.

---

## Diagramas de Arquitetura

### Estrutura de Componentes

```
App
├── QueryClientProvider
│   └── BrowserRouter
│       ├── ProtectedRoute
│       │   ├── CompanyRequiredRoute
│       │   │   └── AppLayout
│       │   │       ├── AppSidebar
│       │   │       └── Index (Dashboard)
│       │   └── SelectCompanyPage
│       └── LoginPage (rota pública)
└── Toast Provider
```

### Fluxo de Contexto de Empresa

```
User Login (token de identidade)
    ↓
Seleção de empresa (SelectCompanyPage)
    ↓
POST /auth/context-switch { company_id }
    ↓
Backend emite token completo com tenant_id/permissions nas claims
    ↓
tokenStorage.setToken() + tokenStorage.setSelectedCompanyId()
    ↓
Todas as requests enviam só Authorization: Bearer <token>
    ↓
Backend deriva a empresa das claims do próprio JWT
```

---

## Evolução Futura

### Planejado

1. **Novos produtos a partir deste base**: ver "Fase 5 — Evolução" em [docs/sdd/02-PLANO-DESENVOLVIMENTO.md](sdd/02-PLANO-DESENVOLVIMENTO.md)
2. **Navegação dinâmica por módulos**: `AppSidebar` populado a partir de `GET /companies/me/modules`
3. **Testes E2E**: Cypress ou Playwright

### Considerações

- Manter simplicidade
- Não misturar lógica de domínio em `AppLayout`/`AppSidebar`/`LoginPage`
- Adicionar complexidade apenas quando necessário
- Sempre documentar decisões arquiteturais (ver [docs/sdd/decision-log.md](sdd/decision-log.md))

---

## Referências

- [React Documentation](https://react.dev/)
- [TanStack Query](https://tanstack.com/query/latest)
- [Clean Architecture](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [React Design Patterns](https://www.patterns.dev/posts/react-patterns)

---

**Última atualização**: Julho 2026
