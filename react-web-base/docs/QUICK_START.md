# ⚡ Quick Start - FrontBase

Guia de início rápido para começar a desenvolver em minutos!

## 🎯 Objetivo

Este guia é para você que quer começar **AGORA** e ler a documentação completa depois.

---

## ✅ Pré-requisitos

- Node.js 18+ instalado ([Download](https://nodejs.org/))
- Git instalado
- Editor de código (VS Code recomendado)

---

## 🚀 Setup em 5 Minutos

### 1. Clone e Instale

```bash
# Clone o repositório
git clone <URL_DO_REPO>
cd FrontBase

# Instale dependências
npm install
```

### 2. Configure Variáveis (Opcional)

```bash
# Crie arquivo .env se necessário
# Em desenvolvimento usa /api (proxy nginx)
```

### 3. Rode o Projeto

```bash
# Inicia servidor de desenvolvimento
npm run dev

# Acesse: http://localhost:5173
```

**Pronto! 🎉**

---

## 📁 Estrutura Rápida

```
src/
├── api/              → Chamadas HTTP
├── components/       → Componentes React
│   └── ui/          → Componentes shadcn/ui
├── hooks/           → Custom hooks
│   └── api/         → Hooks de API com React Query
├── pages/           → Páginas da aplicação
├── types/           → TypeScript types
└── lib/             → Utilitários
```

---

## 🎨 Criar uma Nova Página

```tsx
// src/pages/MinhaPage.tsx
import { AppLayout } from '@/components/AppLayout';
import { PageHeader } from '@/components/PageHeader';

export default function MinhaPage() {
  return (
    <AppLayout>
      <PageHeader 
        title="Minha Página" 
        description="Descrição da página"
      />
      
      <div className="space-y-4">
        {/* Seu conteúdo aqui */}
      </div>
    </AppLayout>
  );
}
```

Adicione a rota em `src/App.tsx`:

```tsx
<Route 
  path="/minha-pagina" 
  element={
    <ProtectedRoute>
      <MinhaPage />
    </ProtectedRoute>
  } 
/>
```

---

## 🔌 Fazer Chamada de API

### 1. Crie o API client

```typescript
// src/api/meuRecurso.ts
import { apiClient } from './client';

export const meuRecursoApi = {
  list: async () => {
    return apiClient.get('/meu-recurso');
  },
  
  create: async (data: any) => {
    return apiClient.post('/meu-recurso', data);
  },
};
```

### 2. Crie o Hook

```typescript
// src/hooks/api/useMeuRecurso.ts
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { meuRecursoApi } from '@/api/meuRecurso';
import { toast } from '@/hooks/use-toast';

export const useMeuRecurso = () => {
  const queryClient = useQueryClient();

  const { data, isLoading } = useQuery({
    queryKey: ['meuRecurso'],
    queryFn: meuRecursoApi.list,
  });

  const createMutation = useMutation({
    mutationFn: meuRecursoApi.create,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['meuRecurso'] });
      toast({ title: 'Criado com sucesso!' });
    },
  });

  return {
    data,
    isLoading,
    create: createMutation.mutate,
  };
};
```

### 3. Use no Componente

```tsx
function MeuComponente() {
  const { data, isLoading, create } = useMeuRecurso();

  if (isLoading) return <div>Carregando...</div>;

  return (
    <div>
      {data?.map(item => (
        <div key={item.id}>{item.name}</div>
      ))}
    </div>
  );
}
```

---

## 🎨 Usar Componentes UI

### Botão

```tsx
import { Button } from '@/components/ui/button';

<Button>Click Me</Button>
<Button variant="destructive">Delete</Button>
<Button variant="outline">Cancel</Button>
```

### Input

```tsx
import { Input } from '@/components/ui/input';

<Input placeholder="Digite algo..." />
```

### Card

```tsx
import { Card, CardHeader, CardTitle, CardContent } from '@/components/ui/card';

<Card>
  <CardHeader>
    <CardTitle>Título</CardTitle>
  </CardHeader>
  <CardContent>
    Conteúdo do card
  </CardContent>
</Card>
```

### Dialog (Modal)

```tsx
import { Dialog, DialogTrigger, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog';

<Dialog>
  <DialogTrigger asChild>
    <Button>Abrir</Button>
  </DialogTrigger>
  <DialogContent>
    <DialogHeader>
      <DialogTitle>Título do Dialog</DialogTitle>
    </DialogHeader>
    <div>Conteúdo</div>
  </DialogContent>
</Dialog>
```

### Notificação

```tsx
import { toast } from '@/hooks/use-toast';

toast({
  title: "Sucesso!",
  description: "Operação concluída.",
});

// Erro
toast({
  title: "Erro",
  description: "Algo deu errado.",
  variant: "destructive",
});
```

---

## 📝 Criar Formulário

```tsx
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { Form, FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form';
import { Input } from '@/components/ui/input';
import { Button } from '@/components/ui/button';

// 1. Definir schema
const formSchema = z.object({
  name: z.string().min(3, 'Mínimo 3 caracteres'),
  email: z.string().email('Email inválido'),
});

function MeuForm() {
  // 2. Criar form
  const form = useForm({
    resolver: zodResolver(formSchema),
    defaultValues: {
      name: '',
      email: '',
    },
  });

  // 3. Handler de submit
  const onSubmit = (data: z.infer<typeof formSchema>) => {
    console.log(data);
    // Chamar API aqui
  };

  // 4. Renderizar
  return (
    <Form {...form}>
      <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-4">
        <FormField
          control={form.control}
          name="name"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Nome</FormLabel>
              <FormControl>
                <Input {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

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

        <Button type="submit">Salvar</Button>
      </form>
    </Form>
  );
}
```

---

## 🎨 Estilização Rápida

### Classes Tailwind Mais Usadas

```tsx
// Layout
<div className="flex items-center justify-between">
<div className="grid grid-cols-3 gap-4">

// Espaçamento
<div className="p-4">        /* Padding */
<div className="m-4">        /* Margin */
<div className="space-y-4">  /* Espaço vertical entre children */

// Cores
<div className="bg-primary text-primary-foreground">
<div className="bg-destructive text-destructive-foreground">

// Texto
<h1 className="text-2xl font-bold">
<p className="text-sm text-muted-foreground">

// Responsivo
<div className="hidden md:block">  /* Esconde em mobile */
<div className="text-sm lg:text-lg"> /* Tamanho responsivo */
```

---

## 🧪 Rodar Testes

```bash
# Rodar todos os testes
npm run test

# Modo watch (desenvolvimento)
npm run test:watch

# Lint
npm run lint
```

---

## 🏗️ Build para Produção

```bash
# Build otimizada
npm run build

# Preview da build
npm run preview
```

---

## 🔐 Autenticação

Já está configurado! Use assim:

```tsx
import { useAuth } from '@/hooks/api/useAuth';

function MeuComponente() {
  const { user, isAuthenticated, logout } = useAuth();

  if (!isAuthenticated) {
    return <div>Não autenticado</div>;
  }

  return (
    <div>
      <p>Olá, {user?.name}</p>
      <Button onClick={() => logout()}>Sair</Button>
    </div>
  );
}
```

---

## 🆘 Comandos Úteis

```bash
# Desenvolvimento
npm run dev              # Inicia dev server

# Build
npm run build            # Build de produção
npm run build:dev        # Build com source maps

# Qualidade
npm run lint             # Rodar linter
npm run test             # Rodar testes
npm run test:watch       # Testes em watch mode

# Preview
npm run preview          # Preview da build
```

---

## 📚 Próximos Passos

Agora que você já começou, leia a documentação completa:

1. **[DEVELOPER_GUIDE.md](./DEVELOPER_GUIDE.md)**: Guia completo do desenvolvedor
2. **[STYLE_GUIDE.md](./STYLE_GUIDE.md)**: Todos os componentes disponíveis
3. **[ARCHITECTURE.md](./ARCHITECTURE.md)**: Como a aplicação funciona
4. **[CONTRIBUTING.md](./CONTRIBUTING.md)**: Como contribuir corretamente

---

## 💡 Dicas

### VS Code Extensions Recomendadas

- **ES7+ React/Redux/React-Native snippets**
- **Tailwind CSS IntelliSense**
- **ESLint**
- **Prettier**
- **Auto Rename Tag**

### Atalhos Úteis

```tsx
// Import automaticamente ao usar componente (VS Code)
Ctrl+Space

// Formatar código
Shift+Alt+F

// Organizar imports
Shift+Alt+O
```

### Snippets

```tsx
// Digite 'rafce' + Tab para criar:
import React from 'react'

function ComponentName() {
  return (
    <div>ComponentName</div>
  )
}

export default ComponentName
```

---

## 🐛 Problemas Comuns

### Porta 5173 já em uso

```bash
# Kill processo na porta
# Mac/Linux
lsof -ti:5173 | xargs kill -9

# Windows
netstat -ano | findstr :5173
taskkill /PID <PID> /F
```

### Module not found

```bash
# Reinstale dependências
rm -rf node_modules
npm install
```

### Build quebrada

```bash
# Limpe cache e reconstrua
rm -rf node_modules dist
npm install
npm run build
```

---

## 🎯 Estrutura Típica de Feature

```
feature/
├── MeuRecursoPage.tsx          # Página principal
├── components/
│   ├── MeuRecursoList.tsx      # Lista de itens
│   ├── MeuRecursoForm.tsx      # Formulário
│   └── MeuRecursoCard.tsx      # Card individual
├── hooks/
│   └── useMeuRecurso.ts        # Hook com React Query
└── api/
    └── meuRecurso.ts           # API client
```

---

## 🎨 Template de Página Completa

```tsx
import { AppLayout } from '@/components/AppLayout';
import { PageHeader } from '@/components/PageHeader';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { useMeuRecurso } from '@/hooks/api/useMeuRecurso';

export default function MeuRecursoPage() {
  const { data, isLoading } = useMeuRecurso();

  return (
    <AppLayout>
      {/* Header */}
      <PageHeader 
        title="Meu Recurso" 
        description="Gerencie seus recursos"
      />

      {/* Conteúdo */}
      <div className="space-y-6">
        {/* Ações */}
        <div className="flex items-center justify-between">
          <div>
            <h2 className="text-2xl font-semibold">Lista</h2>
          </div>
          <Button>+ Novo</Button>
        </div>

        {/* Lista */}
        {isLoading ? (
          <div>Carregando...</div>
        ) : (
          <Card>
            {/* Conteúdo do card */}
          </Card>
        )}
      </div>
    </AppLayout>
  );
}
```

---

**Pronto para começar! 🚀**

Qualquer dúvida, consulte a [documentação completa](./README.md).
