# Estrutura de API - FrontBase

## 📁 Estrutura de Arquivos

```
src/
├── api/
│   ├── client.ts          # Cliente HTTP configurado com interceptors
│   ├── auth.ts             # Endpoints de autenticação (login, context-switch, refresh)
│   ├── companies.ts       # Endpoints de empresa
│   ├── users.ts           # Endpoint de usuário logado
│   └── index.ts           # Exportações centralizadas
├── hooks/
│   └── api/
│       ├── useAuth.ts     # Hook de autenticação
│       └── useCompany.ts  # Hooks de empresa (seleção, módulos)
├── lib/
│   ├── storage.ts         # Gerenciamento de tokens no localStorage
│   ├── errors.ts          # Leitura do envelope de erro do iam-service
│   └── utils.ts           # Utilitários gerais
└── types/
    ├── api.ts             # Tipos genéricos de resposta/erro
    ├── auth.ts            # Tipos de autenticação
    ├── company.ts         # Tipos de empresa
    └── user.ts            # Tipos de usuário
```

## 🔐 Autenticação JWT

O contrato completo (endpoints, envelope de erro, claims, fluxo) está em [docs/sdd/03-INTEGRACAO-IAM-SERVICE.md](sdd/03-INTEGRACAO-IAM-SERVICE.md). Resumo:

- Login (`email`/`password`) devolve só um **token de identidade** — sem `tenant_id`/`permissions`.
- É preciso um **`context-switch`** explícito (escolher empresa) para obter um token completo com `tenant_id`/`permissions`.
- Não existe header `X-Tenant-Id` — o contexto de empresa vive dentro do JWT.
- Refresh é um endpoint público separado (`POST /auth/refresh`), com rotação (o `refreshToken` consumido deixa de valer).

### Configuração

A autenticação é gerenciada automaticamente pelos interceptors do Axios ([src/api/client.ts](../src/api/client.ts)):

1. **Request Interceptor**: adiciona `Authorization: Bearer <token>` em todas as requisições
2. **Response Interceptor**: detecta 401, tenta `POST /auth/refresh` (se houver `refreshToken`) e, se falhar, limpa a sessão e redireciona para `/login`

### Uso

```tsx
import { useAuth } from '@/hooks/api/useAuth';

function LoginComponent() {
  const { login, logout, user, isAuthenticated } = useAuth();

  const handleLogin = () => {
    login({ email: 'user@empresa.com', password: 'pass' });
  };

  return (
    <div>
      {isAuthenticated ? (
        <>
          <p>Bem-vindo, {user?.name}</p>
          <button onClick={logout}>Sair</button>
        </>
      ) : (
        <button onClick={handleLogin}>Entrar</button>
      )}
    </div>
  );
}
```

## 📡 Chamadas de API

### Estrutura Base

Todas as chamadas de API seguem o padrão de [src/api/companies.ts](../src/api/companies.ts):

```typescript
// src/api/resource.ts
import { apiClient } from './client';
import type { Resource } from '@/types/resource';

export const resourceApi = {
  me: async (): Promise<Resource> => {
    return apiClient.get<Resource>('/v1/resources/me');
  },

  getById: async (id: string): Promise<Resource> => {
    return apiClient.get<Resource>(`/v1/resources/${id}`);
  },
};
```

### Hooks Customizados

```typescript
// src/hooks/api/useResource.ts
import { useQuery } from '@tanstack/react-query';
import { resourceApi } from '@/api/resource';

export const useMyResource = () => {
  return useQuery({
    queryKey: ['resources', 'me'],
    queryFn: () => resourceApi.me(),
  });
};
```

## 🎯 Exemplos de Uso

### 1. Selecionar Empresa (context-switch)

```tsx
import { useContextSwitch } from '@/hooks/api/useCompany';

function SelectCompanyForm({ companyId }: { companyId: string }) {
  const { mutate: contextSwitch, isPending } = useContextSwitch();

  return (
    <button onClick={() => contextSwitch(companyId)} disabled={isPending}>
      Selecionar empresa
    </button>
  );
}
```

### 2. Empresa atual (Dashboard)

```tsx
import { useMyCompany } from '@/hooks/api/useCompany';

function CompanyCard() {
  const { data: company, isLoading } = useMyCompany();

  if (isLoading) return <div>Carregando...</div>;

  return <div>{company?.corporate_name}</div>;
}
```

### 3. Módulos ativos da empresa

```tsx
import { useMyModules } from '@/hooks/api/useCompany';

function ModulesList() {
  const { data: modules } = useMyModules();

  return (
    <ul>
      {modules?.map((module) => (
        <li key={module.id}>{module.name}</li>
      ))}
    </ul>
  );
}
```

### 4. Usuário logado

```tsx
import { useMe } from '@/hooks/api/useAuth';

function UserGreeting() {
  const { data: user } = useMe();

  return <p>Olá, {user?.name}</p>;
}
```

## ⚙️ Configuração

### Variáveis de Ambiente

Em desenvolvimento, a aplicação usa `/api` como base URL (proxy). Em produção:

```env
VITE_API_URL=https://api.production.com
```

### QueryClient

O QueryClient está configurado no [App.tsx](../src/App.tsx) com as seguintes opções:

```typescript
const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 1000 * 60 * 5, // 5 minutos
      retry: 1,
      refetchOnWindowFocus: false,
    },
  },
});
```

## 🔄 Cache e Invalidação

O React Query gerencia automaticamente o cache. Para invalidar:

```typescript
const queryClient = useQueryClient();

// Invalidar todas as queries de empresa
queryClient.invalidateQueries({ queryKey: ['companies'] });

// Atualizar dados diretamente no cache
queryClient.setQueryData(['companies', 'me'], newCompanyData);
```

## 🛡️ Tratamento de Erros

### Global (Interceptor)

Erros 401 são tratados automaticamente pelo interceptor: tenta refresh e, se falhar, limpa tokens e redireciona para login.

### Por Hook

```typescript
import { getErrorMessage } from '@/lib/errors';

const contextSwitchMutation = useMutation({
  mutationFn: (companyId: string) => authApi.contextSwitch(companyId),
  onError: (error) => {
    toast({
      title: 'Erro ao selecionar empresa',
      description: getErrorMessage(error, 'Tente novamente.'),
      variant: 'destructive',
    });
  },
});
```

## 📝 Adicionando Novos Recursos

Para adicionar um novo recurso de domínio (ao estender este base para um produto — ver "Fase 5 — Evolução" em [docs/sdd/02-PLANO-DESENVOLVIMENTO.md](sdd/02-PLANO-DESENVOLVIMENTO.md)):

1. **Criar API**: `src/api/orders.ts`
2. **Criar Hook**: `src/hooks/api/useOrders.ts`
3. **Adicionar Tipos**: `src/types/order.ts`
4. **Exportar**: adicionar em `src/api/index.ts`

Exemplo completo em [src/api/companies.ts](../src/api/companies.ts) + [src/hooks/api/useCompany.ts](../src/hooks/api/useCompany.ts).

## 🎨 Boas Práticas

1. **Sempre use os hooks** ao invés de chamar a API diretamente
2. **Invalidate queries** após mutações para manter dados sincronizados
3. **Use loading states** para melhorar UX
4. **Trate erros** lendo o envelope real do iam-service (`getErrorMessage`/`getErrorInternalCode` em `src/lib/errors.ts`)
5. **Type safety**: Sempre defina tipos TypeScript para requests/responses
6. **Keys consistentes**: Use o mesmo padrão de queryKey em todo o app

## 🔍 Debug

Para visualizar o estado do React Query, instale o devtools:

```bash
npm install @tanstack/react-query-devtools
```

E adicione no [App.tsx](../src/App.tsx):

```tsx
import { ReactQueryDevtools } from '@tanstack/react-query-devtools';

// Dentro do QueryClientProvider
<ReactQueryDevtools initialIsOpen={false} />
```
