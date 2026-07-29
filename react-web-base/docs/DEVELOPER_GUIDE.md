# 📘 Guia do Desenvolvedor - FrontBase

> Documentação completa para desenvolvedores do projeto-base whitelabel

## 📋 Índice

1. [Visão Geral](#-visão-geral)
2. [Stack Tecnológica](#-stack-tecnológica)
3. [Estrutura do Projeto](#-estrutura-do-projeto)
4. [Configuração do Ambiente](#-configuração-do-ambiente)
5. [Padrões de Desenvolvimento](#-padrões-de-desenvolvimento)
6. [Arquitetura e Fluxos](#-arquitetura-e-fluxos)
7. [Autenticação e Autorização](#-autenticação-e-autorização)
8. [Integração com API](#-integração-com-api)
9. [Componentes e UI](#-componentes-e-ui)
10. [Testes](#-testes)
11. [Build e Deploy](#-build-e-deploy)
12. [Convenções e Boas Práticas](#-convenções-e-boas-práticas)
13. [Troubleshooting](#-troubleshooting)

---

## 🎯 Visão Geral

O **FrontBase** é o projeto-base whitelabel em React/TypeScript/Vite usado como ponto de partida para novos sistemas web do grupo. Contém apenas Login, Seleção de Empresa, Dashboard pós-login e a biblioteca de componentes/design system (shadcn/ui + Tailwind) — sem nenhuma lógica de negócio de domínio, que é adicionada por cada produto que nascer a partir deste base.

### Características Principais

- **Multi-empresa**: seleção explícita de empresa após o login, via `context-switch`
- **Autenticação JWT**: sistema com refresh token e rotação, integrado ao `iam-service`
- **Interface Moderna**: UI responsiva construída com shadcn/ui e Tailwind CSS
- **Cache de dados**: estado assíncrono gerenciado via TanStack Query
- **TypeScript**: tipagem completa em todo o projeto

Para o contrato técnico exato de integração com o `iam-service`, ver [docs/sdd/03-INTEGRACAO-IAM-SERVICE.md](sdd/03-INTEGRACAO-IAM-SERVICE.md).

---

## 🛠️ Stack Tecnológica

### Core

| Tecnologia | Versão | Propósito |
|------------|--------|-----------|
| **React** | 18.3.1 | Framework UI principal |
| **TypeScript** | 5.8.3 | Linguagem de programação |
| **Vite** | 5.4.19 | Build tool e dev server |
| **React Router** | 6.30.1 | Roteamento SPA |

### Estado e Dados

| Tecnologia | Versão | Propósito |
|------------|--------|-----------|
| **TanStack Query** | 5.83.0 | Cache e gerenciamento de estado assíncrono |
| **Axios** | 1.13.4 | Cliente HTTP |
| **Zod** | 3.25.76 | Validação de schemas |
| **React Hook Form** | 7.61.1 | Gerenciamento de formulários |

### UI e Estilização

| Tecnologia | Versão | Propósito |
|------------|--------|-----------|
| **Tailwind CSS** | 3.4.17 | Framework CSS utility-first |
| **shadcn/ui** | - | Biblioteca de componentes |
| **Radix UI** | - | Componentes primitivos acessíveis |
| **Lucide React** | 0.462.0 | Ícones |
| **Framer Motion** | 12.33.0 | Animações |

### Ferramentas de Desenvolvimento

| Tecnologia | Versão | Propósito |
|------------|--------|-----------|
| **ESLint** | 9.32.0 | Linter |
| **Vitest** | 3.2.4 | Framework de testes |
| **Testing Library** | 16.0.0 | Utilities de teste React |

---

## 📁 Estrutura do Projeto

```
FrontBase/
│
├── docs/                          # Documentação do projeto
│   ├── sdd/                       # Spec-Driven Development (plano, contrato IAM, decisões)
│   ├── API_STRUCTURE.md           # Estrutura da API
│   └── DEVELOPER_GUIDE.md         # Este documento
│
├── public/                        # Arquivos estáticos
│   └── robots.txt
│
├── src/                          # Código fonte
│   ├── main.tsx                  # Entry point da aplicação
│   ├── App.tsx                   # Configuração de rotas e providers
│   ├── index.css                 # Estilos globais
│   │
│   ├── api/                      # Camada de comunicação com API
│   │   ├── client.ts             # Cliente HTTP configurado
│   │   ├── auth.ts               # Endpoints de autenticação (login, context-switch, refresh)
│   │   ├── companies.ts          # Endpoints de empresa
│   │   ├── users.ts              # Endpoint de usuário logado
│   │   └── index.ts              # Exportações centralizadas
│   │
│   ├── components/               # Componentes React
│   │   ├── AppLayout.tsx         # Layout principal da aplicação
│   │   ├── AppSidebar.tsx        # Sidebar de navegação
│   │   ├── NavLink.tsx           # Link de navegação customizado
│   │   ├── PageHeader.tsx        # Header de páginas
│   │   ├── ProtectedRoute.tsx    # Gate de autenticação
│   │   ├── CompanyRequiredRoute.tsx # Gate de empresa selecionada
│   │   ├── CompanySelector.tsx   # Seletor de empresa (context-switch)
│   │   └── ui/                   # Componentes shadcn/ui
│   │
│   ├── hooks/                    # Custom hooks
│   │   ├── use-mobile.tsx        # Hook para detectar mobile
│   │   ├── use-toast.ts          # Hook de notificações
│   │   └── api/                  # Hooks de integração com API
│   │       ├── useAuth.ts        # Hook de autenticação
│   │       └── useCompany.ts     # Hooks de empresa (seleção, módulos)
│   │
│   ├── lib/                      # Bibliotecas e utilitários
│   │   ├── storage.ts            # Gerenciamento de localStorage
│   │   ├── errors.ts             # Leitura do envelope de erro do iam-service
│   │   ├── utils.ts              # Funções utilitárias
│   │   └── formatters/
│   │       └── dates.ts          # Formatação de datas
│   │
│   ├── pages/                    # Páginas da aplicação
│   │   ├── Index.tsx             # Dashboard/Home
│   │   ├── LoginPage.tsx         # Página de login
│   │   ├── SelectCompanyPage.tsx # Página de seleção de empresa
│   │   └── NotFound.tsx          # Página 404
│   │
│   ├── types/                    # Definições de tipos TypeScript
│   │   ├── api.ts                # Tipos genéricos de resposta/erro
│   │   ├── auth.ts               # Tipos de autenticação
│   │   ├── company.ts            # Tipos de empresa
│   │   └── user.ts                # Tipos de usuário
│   │
│   └── test/                     # Arquivos de teste
│       └── setup.ts              # Configuração do Vitest
│
├── package.json                  # Dependências e scripts
├── tsconfig.json                 # Configuração TypeScript
├── vite.config.ts               # Configuração Vite
├── vitest.config.ts             # Configuração Vitest
├── tailwind.config.ts           # Configuração Tailwind
├── eslint.config.js             # Configuração ESLint
└── components.json              # Configuração shadcn/ui
```

---

## ⚙️ Configuração do Ambiente

### Pré-requisitos

- **Node.js**: >= 18.0.0 (recomendado usar [nvm](https://github.com/nvm-sh/nvm))
- **npm**: Gerenciador de pacotes
- **Git**: Controle de versão

### Instalação

```bash
# 1. Clone o repositório
git clone <URL_DO_REPOSITORIO>

# 2. Entre no diretório
cd FrontBase

# 3. Instale as dependências
npm install
```

### Variáveis de Ambiente

Em desenvolvimento, a aplicação usa `/api` como base URL (proxy para o `iam-service`). Em produção, configure:

```env
VITE_API_URL=https://api.production.com
```

### Scripts Disponíveis

```bash
# Desenvolvimento - inicia servidor local na porta 5173
npm run dev

# Build de produção
npm run build

# Build de desenvolvimento (com source maps)
npm run build:dev

# Preview da build
npm run preview

# Linting
npm run lint

# Testes
npm run test          # Roda testes uma vez
npm run test:watch    # Roda testes em modo watch
```

---

## 🎨 Padrões de Desenvolvimento

### Estrutura de Componentes

#### Componente Funcional Padrão

```tsx
import { ReactNode } from 'react';
import { cn } from '@/lib/utils';

interface MyComponentProps {
  children: ReactNode;
  className?: string;
  variant?: 'primary' | 'secondary';
}

export function MyComponent({ 
  children, 
  className,
  variant = 'primary' 
}: MyComponentProps) {
  return (
    <div className={cn(
      'base-classes',
      variant === 'primary' && 'primary-classes',
      className
    )}>
      {children}
    </div>
  );
}
```

### Estrutura de Páginas

```tsx
import { AppLayout } from '@/components/AppLayout';
import { PageHeader } from '@/components/PageHeader';
import { useMyCompany } from '@/hooks/api/useCompany';

export default function MyPage() {
  const { data: company, isLoading, error } = useMyCompany();

  if (isLoading) return <div>Carregando...</div>;
  if (error) return <div>Erro ao carregar</div>;

  return (
    <AppLayout>
      <PageHeader 
        title="Minha Página" 
        description="Descrição da página"
      />
      
      <div className="space-y-4">
        {/* Conteúdo da página */}
      </div>
    </AppLayout>
  );
}
```

### Hooks Customizados de API

Padrão para criar hooks de integração com API, seguindo o exemplo de [src/hooks/api/useCompany.ts](../src/hooks/api/useCompany.ts):

```tsx
import { useQuery } from '@tanstack/react-query';
import { companiesApi } from '@/api/companies';

export const useMyCompany = () => {
  return useQuery({
    queryKey: ['companies', 'me'],
    queryFn: () => companiesApi.me(),
  });
};
```

Para mutações, siga o padrão de `useAuth.ts` (ex: `contextSwitch`):

```tsx
import { useMutation } from '@tanstack/react-query';
import { authApi } from '@/api/auth';
import { toast } from '@/hooks/use-toast';

export const useContextSwitch = () => {
  return useMutation({
    mutationFn: (companyId: string) => authApi.contextSwitch(companyId),
    onError: () => {
      toast({
        title: 'Erro ao selecionar empresa',
        variant: 'destructive',
      });
    },
  });
};
```

### Estrutura de API Client

Padrão para criar módulos de API, seguindo o exemplo de [src/api/companies.ts](../src/api/companies.ts):

```typescript
// src/api/resource.ts
import { apiClient } from './client';
import type { Resource } from '@/types/resource';

export const resourceApi = {
  /**
   * Busca um recurso por ID
   */
  getById: async (id: string): Promise<Resource> => {
    return apiClient.get<Resource>(`/resources/${id}`);
  },

  /**
   * Cria um novo recurso
   */
  create: async (data: Omit<Resource, 'id' | 'created_at'>): Promise<Resource> => {
    return apiClient.post<Resource>('/resources', data);
  },
};
```

---

## 🏗️ Arquitetura e Fluxos

### Fluxo de Dados

```
┌──────────────┐
│  Componente  │
│    (Page)    │
└──────┬───────┘
       │
       │ usa
       ▼
┌──────────────┐
│  Custom Hook │
│  (useXXX)    │
└──────┬───────┘
       │
       │ usa React Query
       ▼
┌──────────────┐
│  API Client  │
│  (xxxApi)    │
└──────┬───────┘
       │
       │ HTTP Request
       ▼
┌──────────────┐
│  iam-service │
│   REST API   │
└──────────────┘
```

### Fluxo de Autenticação

O contrato completo está em [docs/sdd/03-INTEGRACAO-IAM-SERVICE.md](sdd/03-INTEGRACAO-IAM-SERVICE.md). Resumo:

```
┌──────────────────────────────────────────────────────────┐
│                    Login Flow                             │
└──────────────────────────────────────────────────────────┘

1. Usuário entra email/senha
   ↓
2. POST /api/v1/auth/login { email, password }
   ↓
3. Backend retorna token de IDENTIDADE:
   { token, expireAt }
   (sem tenant_id, sem permissions, sem refreshToken)
   ↓
4. Redireciona para /select-company
   ↓
5. Usuário escolhe uma empresa da lista
   ↓
6. POST /api/v1/auth/context-switch { company_id }
   ↓
7. Backend retorna token COMPLETO:
   { token, refreshToken, expireAt }
   (agora com tenant_id + permissions nas claims)
   ↓
8. Redireciona para o dashboard

┌──────────────────────────────────────────────────────────┐
│                 Refresh Token Flow                        │
└──────────────────────────────────────────────────────────┘

1. Request retorna 401
   ↓
2. Interceptor detecta 401
   ↓
3. Verifica se tem refreshToken (só existe após o 1º context-switch)
   ↓
4. POST /api/v1/auth/refresh { refreshToken }  (sem Authorization header)
   ↓
5. Recebe { token, refreshToken, expireAt } — refreshToken é rotacionado
   ↓
6. Atualiza tokens no localStorage
   ↓
7. Reexecuta request original
   ↓
8. Se falhar → redireciona para /login
```

### Cache Strategy (TanStack Query)

O projeto usa as seguintes estratégias de cache:

```typescript
// Configuração global (App.tsx)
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

**Invalidação de Cache:**

- Após `context-switch`: `queryClient.invalidateQueries({ queryKey: ['companies'] })`
- Após qualquer mutação que altere dado exibido em outra query: invalidar a `queryKey` correspondente

---

## 🔐 Autenticação e Autorização

### Sistema de Autenticação

O sistema usa **JWT (JSON Web Tokens)** com as seguintes características:

- **Token de identidade**: devolvido pelo login, sem `tenant_id`/`permissions`
- **Token completo**: devolvido pelo `context-switch`, com `tenant_id`/`permissions` nas claims
- **Refresh Token**: token opaco, só existe após o primeiro `context-switch`, com rotação (o token consumido deixa de valer)
- **Global Admin**: usuários que podem gerenciar múltiplas empresas — o flag `is_global_admin` só é conhecido via `GET /users/me`, nunca no momento do login

### Estrutura de Tokens

Os tokens são armazenados no `localStorage` (ver [src/lib/storage.ts](../src/lib/storage.ts)):

```typescript
// Estrutura no localStorage
{
  "authToken": "eyJhbGciOiJIUzI1NiIs...",
  "authTokenExpireAt": "2026-07-16T18:00:00Z",
  "refreshToken": "opaco-so-apos-context-switch",
  "selectedCompanyId": "uuid-da-empresa",
  "user": {
    "id": "uuid",
    "name": "Nome Completo",
    "email": "usuario@empresa.com",
    "is_global_admin": false
  }
}
```

### Interceptors HTTP

O cliente Axios possui interceptors automáticos (ver [src/api/client.ts](../src/api/client.ts)):

**Request Interceptor:**
```typescript
// Adiciona automaticamente em todas as requisições:
headers: {
  'Authorization': 'Bearer {token}'
}
// Não existe header X-Tenant-Id — o contexto de empresa vive dentro do JWT.
```

**Response Interceptor:**
```typescript
// Detecta 401 e automaticamente:
// 1. Se houver refreshToken, chama POST /auth/refresh
// 2. Se sucesso, reexecuta request
// 3. Se falha (ou não há refreshToken), redireciona para /login
```

### Rotas Protegidas

Use o componente `ProtectedRoute` para exigir autenticação e `CompanyRequiredRoute` para exigir uma empresa selecionada:

```tsx
import { ProtectedRoute } from '@/components/ProtectedRoute';
import { CompanyRequiredRoute } from '@/components/CompanyRequiredRoute';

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

### Uso no Componente

```tsx
import { useAuth } from '@/hooks/api/useAuth';

function MyComponent() {
  const { user, isAuthenticated, logout } = useAuth();

  if (!isAuthenticated) {
    return <div>Não autenticado</div>;
  }

  return (
    <div>
      <p>Olá, {user?.name}</p>
      <button onClick={() => logout()}>Sair</button>
    </div>
  );
}
```

---

## 🔌 Integração com API

### Base URL Configuration

```typescript
// Configuração automática baseada no ambiente
export const API_BASE_URL = import.meta.env.DEV 
  ? '/api'  // Desenvolvimento: usa proxy
  : import.meta.env.VITE_API_URL || 'https://api.production.com';
```

### Tipos de Requisições

#### GET - Empresa atual

```typescript
const { data: company, isLoading } = useMyCompany();
```

#### GET - Usuário logado

```typescript
const { data: user } = useMe();
```

#### POST - Context switch (seleção de empresa)

```typescript
const { mutate: contextSwitch, isPending } = useContextSwitch();

contextSwitch(companyId);
```

### Tratamento de Erros

```typescript
import { getErrorMessage, getErrorInternalCode } from '@/lib/errors';

try {
  await companiesApi.me();
} catch (error) {
  console.error(getErrorMessage(error, 'Erro ao carregar empresa'));
  console.error(getErrorInternalCode(error)); // ex: COMPANY_040
}
```

### Response Types

```typescript
// Envelope de erro real do iam-service (ver src/types/api.ts)
interface ApiErrorEnvelope {
  http_code: number;
  message: string;
  internal_code: string;
}
```

---

## 🎨 Componentes e UI

### Sistema de Design

O projeto usa **shadcn/ui**, uma coleção de componentes reutilizáveis construídos com:

- **Radix UI**: Componentes primitivos acessíveis
- **Tailwind CSS**: Estilização utility-first
- **CVA**: Class Variance Authority para variantes

### Componentes Disponíveis

Todos os componentes estão em `src/components/ui/`:

- **Formulários**: Button, Input, Textarea, Select, Checkbox, Radio, Switch
- **Feedback**: Alert, Toast, Dialog, AlertDialog
- **Layout**: Card, Separator, Tabs, Accordion, Collapsible
- **Navegação**: Breadcrumb, Dropdown Menu, Navigation Menu, Sidebar
- **Data Display**: Table, Badge, Avatar, Tooltip
- **Overlay**: Dialog, Sheet, Popover, Hover Card
- **Premium**: Carousel, Command, Chart

### Uso de Componentes

```tsx
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Card, CardHeader, CardTitle, CardContent } from '@/components/ui/card';

function MyForm() {
  return (
    <Card>
      <CardHeader>
        <CardTitle>Formulário de Exemplo</CardTitle>
      </CardHeader>
      <CardContent>
        <div className="space-y-4">
          <Input placeholder="Nome" />
          <Button>Salvar</Button>
        </div>
      </CardContent>
    </Card>
  );
}
```

### Formulários com React Hook Form + Zod

```tsx
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { Form, FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form';
import { Input } from '@/components/ui/input';
import { Button } from '@/components/ui/button';

// Schema de validação
const formSchema = z.object({
  email: z.string().email('Email inválido'),
  password: z.string().min(1, 'Senha obrigatória'),
});

type FormData = z.infer<typeof formSchema>;

function LoginForm() {
  const form = useForm<FormData>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      email: '',
      password: '',
    },
  });

  const onSubmit = (data: FormData) => {
    console.log(data);
  };

  return (
    <Form {...form}>
      <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-4">
        <FormField
          control={form.control}
          name="email"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Email</FormLabel>
              <FormControl>
                <Input type="email" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="password"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Senha</FormLabel>
              <FormControl>
                <Input type="password" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <Button type="submit">Entrar</Button>
      </form>
    </Form>
  );
}
```

### Notificações (Toast)

```tsx
import { toast } from '@/hooks/use-toast';

// Toast de sucesso
toast({
  title: 'Sucesso!',
  description: 'Operação realizada com sucesso.',
});

// Toast de erro
toast({
  title: 'Erro',
  description: 'Algo deu errado.',
  variant: 'destructive',
});
```

### Tema e Cores

O sistema usa variáveis CSS para temas:

```css
/* Cores principais definidas em index.css */
:root {
  --background: 0 0% 100%;
  --foreground: 222.2 84% 4.9%;
  --primary: 222.2 47.4% 11.2%;
  --secondary: 210 40% 96.1%;
  --destructive: 0 84.2% 60.2%;
  --muted: 210 40% 96.1%;
  --accent: 210 40% 96.1%;
  /* ... outras cores */
}
```

Usando no Tailwind:

```tsx
<div className="bg-background text-foreground">
  <Button variant="default">Primary Button</Button>
  <Button variant="destructive">Delete</Button>
  <Button variant="outline">Outline</Button>
</div>
```

### Utilitário cn()

Função helper para combinar classes:

```tsx
import { cn } from '@/lib/utils';

<div className={cn(
  'base-class',
  isActive && 'active-class',
  isDisabled && 'disabled-class',
  className // prop externa
)} />
```

---

## 🧪 Testes

### Configuração

O projeto usa **Vitest** + **Testing Library**.

```typescript
// vitest.config.ts
import { defineConfig } from 'vitest/config';

export default defineConfig({
  test: {
    globals: true,
    environment: 'jsdom',
    setupFiles: './src/test/setup.ts',
  },
});
```

### Executar Testes

```bash
# Rodar todos os testes
npm run test

# Modo watch (desenvolvimento)
npm run test:watch

# Com coverage
npm run test -- --coverage
```

### Exemplo de Teste

```typescript
// src/components/MyComponent.test.tsx
import { render, screen } from '@testing-library/react';
import { expect, test, describe } from 'vitest';
import MyComponent from './MyComponent';

describe('MyComponent', () => {
  test('renders correctly', () => {
    render(<MyComponent />);
    expect(screen.getByText('Hello World')).toBeInTheDocument();
  });

  test('handles click events', async () => {
    const { user } = render(<MyComponent />);
    const button = screen.getByRole('button');
    
    await user.click(button);
    
    expect(screen.getByText('Clicked!')).toBeInTheDocument();
  });
});
```

### Teste de Hooks

```typescript
import { renderHook, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useMyCompany } from './useCompany';

const createWrapper = () => {
  const queryClient = new QueryClient();
  return ({ children }) => (
    <QueryClientProvider client={queryClient}>
      {children}
    </QueryClientProvider>
  );
};

test('useMyCompany fetches data', async () => {
  const { result } = renderHook(() => useMyCompany(), {
    wrapper: createWrapper(),
  });

  await waitFor(() => {
    expect(result.current.data).toBeDefined();
  });
});
```

---

## 📦 Build e Deploy

### Build de Produção

```bash
# Gera build otimizada em /dist
npm run build

# Preview da build localmente
npm run preview
```

### Build de Desenvolvimento

```bash
# Build com source maps para debug
npm run build:dev
```

### Estrutura de Build

```
dist/
├── assets/
│   ├── index-[hash].js      # JavaScript bundle
│   ├── index-[hash].css     # CSS bundle
│   └── [outros assets]
├── index.html
└── robots.txt
```

### Variáveis de Ambiente para Produção

```env
VITE_API_URL=https://api.production.com
```

### Deploy

O projeto pode ser deployado em qualquer serviço de hospedagem estática:

- **Vercel**: `vercel --prod`
- **Netlify**: `netlify deploy --prod`
- **AWS S3 + CloudFront**
- **GitHub Pages**

### Configuração de Servidor

Para SPA com React Router, configure o servidor para redirecionar todas as rotas para `index.html`:

**Nginx:**
```nginx
location / {
  try_files $uri $uri/ /index.html;
}
```

**Vercel (vercel.json):**
```json
{
  "rewrites": [
    { "source": "/(.*)", "destination": "/index.html" }
  ]
}
```

---

## 📝 Convenções e Boas Práticas

### Nomenclatura

#### Arquivos

- **Componentes**: PascalCase → `MyComponent.tsx`
- **Hooks**: camelCase com prefixo 'use' → `useMyHook.ts`
- **Utilities**: camelCase → `myUtility.ts`
- **Types**: camelCase → `company.ts`, `api.ts`
- **Pages**: PascalCase → `SelectCompanyPage.tsx`

#### Código

- **Componentes**: PascalCase → `MyComponent`
- **Funções**: camelCase → `handleClick`
- **Constantes**: UPPER_SNAKE_CASE → `API_BASE_URL`
- **Interfaces**: PascalCase → `MyInterface`
- **Types**: PascalCase → `MyType`

### Organização de Imports

```typescript
// 1. Imports externos
import { useState, useEffect } from 'react';
import { useQuery } from '@tanstack/react-query';

// 2. Imports internos (usando @/)
import { Button } from '@/components/ui/button';
import { useAuth } from '@/hooks/api/useAuth';
import type { Company } from '@/types/company';

// 3. Imports relativos
import { MyLocalComponent } from './MyLocalComponent';
```

### TypeScript

#### Sempre tipar props de componentes

```typescript
interface MyComponentProps {
  title: string;
  onClose: () => void;
  children?: ReactNode;
}

export function MyComponent({ title, onClose, children }: MyComponentProps) {
  // ...
}
```

#### Evitar `any`, preferir `unknown`

```typescript
// ❌ Ruim
function handleData(data: any) {}

// ✅ Bom
function handleData(data: unknown) {
  if (typeof data === 'string') {
    // TypeScript sabe que data é string aqui
  }
}
```

#### Usar type guards

```typescript
function isCompany(obj: unknown): obj is Company {
  return (
    typeof obj === 'object' &&
    obj !== null &&
    'id' in obj &&
    'corporate_name' in obj
  );
}
```

### React

#### Preferir function components

```typescript
// ✅ Preferido
export function MyComponent() {
  return <div>Hello</div>;
}

// ❌ Evitar class components (legado)
export class MyComponent extends React.Component {
  render() {
    return <div>Hello</div>;
  }
}
```

#### Usar hooks corretamente

```typescript
// ✅ Correto - hooks no topo do componente
function MyComponent() {
  const [count, setCount] = useState(0);
  const { data } = useQuery(...);

  return <div>{count}</div>;
}

// ❌ Errado - hooks condicionais
function MyComponent({ show }) {
  if (show) {
    const [count, setCount] = useState(0); // ❌ Nunca!
  }
}
```

#### Evitar prop drilling, usar context quando necessário

```typescript
// Para dados globais (tema, auth, etc)
const AuthContext = createContext<AuthContextType | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null);
  
  return (
    <AuthContext.Provider value={{ user, setUser }}>
      {children}
    </AuthContext.Provider>
  );
}
```

### CSS/Tailwind

#### Preferir classes utilitárias

```tsx
// ✅ Preferido
<div className="flex items-center justify-between p-4 bg-white rounded-lg shadow">

// ❌ Evitar CSS customizado quando possível
<div className="my-custom-class">
```

#### Usar `cn()` para classes condicionais

```tsx
<div className={cn(
  'base-class',
  isActive && 'active-class',
  className
)} />
```

#### Responsividade mobile-first

```tsx
<div className="
  w-full           /* mobile */
  md:w-1/2         /* tablet */
  lg:w-1/3         /* desktop */
">
```

### Git

#### Commits semânticos

```bash
feat: adiciona seletor de empresa
fix: corrige bug no login
docs: atualiza README
style: formata código
refactor: reorganiza estrutura de pastas
test: adiciona testes para useAuth
chore: atualiza dependências
```

#### Branches

```
main              → produção
develop           → desenvolvimento
feature/xxx       → novas funcionalidades
fix/xxx           → correções
hotfix/xxx        → correções urgentes
```

---

## 🔧 Troubleshooting

### Problemas Comuns

#### 1. Erro de CORS

**Problema**: Requisições bloqueadas por CORS

**Solução**: Verifique se o proxy configurado em `vite.config.ts` (dev) ou no servidor (produção) está direcionando `/api` para o `iam-service`.

#### 2. Token expirado

**Problema**: Usuário continua fazendo logout

**Solução**: Verifique os logs do browser. O refresh token deve estar funcionando automaticamente (só existe após o primeiro `context-switch`). Se não estiver:

```typescript
// Limpe o localStorage e faça login novamente
localStorage.clear();
window.location.href = '/login';
```

#### 3. Build falha

**Problema**: `npm run build` gera erros

**Solução**:
```bash
# Limpe cache e node_modules
rm -rf node_modules dist
npm install
npm run build
```

#### 4. TypeScript errors

**Problema**: Muitos erros de tipo

**Solução**:
```bash
# Verifique a configuração do TypeScript
npx tsc --noEmit -p tsconfig.app.json

# Se necessário, reconstrua types
rm -rf node_modules/.vite
```

#### 5. Componentes shadcn/ui não funcionam

**Problema**: Componentes não renderizam corretamente

**Solução**: Verifique se o `components.json` está correto:

```json
{
  "$schema": "https://ui.shadcn.com/schema.json",
  "style": "default",
  "tailwind": {
    "config": "tailwind.config.ts",
    "css": "src/index.css",
    "baseColor": "slate",
    "cssVariables": true
  },
  "aliases": {
    "components": "@/components",
    "utils": "@/lib/utils"
  }
}
```

#### 6. Hot reload não funciona

**Problema**: Mudanças não aparecem automaticamente

**Solução**:
```bash
# Reinicie o servidor de desenvolvimento
# Ctrl+C para parar
npm run dev
```

### Debug

#### React DevTools

Instale a extensão React DevTools no navegador para inspecionar componentes e estado.

#### TanStack Query DevTools

Adicione em desenvolvimento:

```tsx
import { ReactQueryDevtools } from '@tanstack/react-query-devtools';

function App() {
  return (
    <QueryClientProvider client={queryClient}>
      {/* ... */}
      <ReactQueryDevtools initialIsOpen={false} />
    </QueryClientProvider>
  );
}
```

#### Network Debugging

Use as ferramentas de desenvolvedor do navegador:
- **Network tab**: Veja todas as requisições HTTP
- **Console**: Veja logs e erros
- **Application → Local Storage**: Veja tokens armazenados

---

## 📚 Recursos Adicionais

### Documentação Oficial

- [React](https://react.dev/)
- [TypeScript](https://www.typescriptlang.org/docs/)
- [Vite](https://vitejs.dev/)
- [TanStack Query](https://tanstack.com/query/latest)
- [React Router](https://reactrouter.com/)
- [shadcn/ui](https://ui.shadcn.com/)
- [Tailwind CSS](https://tailwindcss.com/)
- [Radix UI](https://www.radix-ui.com/)

### Documentação do Projeto

- [API_STRUCTURE.md](./API_STRUCTURE.md) - Detalhes sobre a estrutura da API
- [docs/sdd/](./sdd/) - Plano SDD completo e contrato de integração com o iam-service

### Comunidade

- Stack Overflow
- Discord do React
- GitHub Issues

---

## 🤝 Contribuindo

### Checklist para Pull Requests

- [ ] Código segue os padrões do projeto
- [ ] TypeScript sem erros (`npx tsc --noEmit -p tsconfig.app.json`)
- [ ] ESLint sem warnings (`npm run lint`)
- [ ] Testes passando (`npm run test`)
- [ ] Build funcionando (`npm run build`)
- [ ] Documentação atualizada (se necessário)
- [ ] Commit messages semânticos

### Code Review

Pontos de atenção:

1. **Performance**: Evite re-renders desnecessários
2. **Acessibilidade**: Componentes devem ser acessíveis
3. **Responsividade**: Teste em mobile, tablet e desktop
4. **Security**: Nunca exponha tokens ou dados sensíveis
5. **UX**: Feedback visual para ações do usuário

---

## 📞 Suporte

Para dúvidas ou problemas:

1. Consulte esta documentação
2. Verifique o [Troubleshooting](#-troubleshooting)
3. Consulte a [documentação da API](./API_STRUCTURE.md)
4. Abra uma issue no repositório
5. Entre em contato com a equipe de desenvolvimento

---

**Última atualização**: Julho de 2026

**Versão**: 2.0.0
