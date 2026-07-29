# 🎨 Guia de Estilo e Componentes

Este documento define o sistema de design e componentes UI do FrontBase.

## 📋 Índice

1. [Sistema de Design](#sistema-de-design)
2. [Cores](#cores)
3. [Tipografia](#tipografia)
4. [Espaçamento](#espaçamento)
5. [Componentes](#componentes)
6. [Padrões de Interface](#padrões-de-interface)
7. [Responsividade](#responsividade)
8. [Acessibilidade](#acessibilidade)
9. [Animações](#animações)
10. [Ícones](#ícones)

---

## Sistema de Design

O projeto usa **shadcn/ui** como base, construído sobre:

- **Radix UI**: Componentes primitivos acessíveis
- **Tailwind CSS**: Framework utility-first
- **CVA**: Variantes de componentes
- **Lucide React**: Biblioteca de ícones

### Princípios

1. **Consistência**: Padrões visuais uniformes
2. **Acessibilidade**: WCAG 2.1 AA compliance
3. **Responsividade**: Mobile-first approach
4. **Performance**: Otimização de renderização
5. **Simplicidade**: UI limpa e intuitiva

---

## Cores

### Paleta Principal

```css
/* Definidas em src/index.css */

/* Background & Foreground */
--background: 0 0% 100%;           /* Branco */
--foreground: 222.2 84% 4.9%;      /* Preto quase total */

/* Primary (Ação principal) */
--primary: 222.2 47.4% 11.2%;      /* Azul escuro */
--primary-foreground: 210 40% 98%; /* Branco azulado */

/* Secondary (Ação secundária) */
--secondary: 210 40% 96.1%;        /* Cinza claro */
--secondary-foreground: 222.2 47.4% 11.2%;

/* Destructive (Ações destrutivas) */
--destructive: 0 84.2% 60.2%;      /* Vermelho */
--destructive-foreground: 210 40% 98%;

/* Muted (Elementos sutis) */
--muted: 210 40% 96.1%;            /* Cinza muito claro */
--muted-foreground: 215.4 16.3% 46.9%;

/* Accent (Destaques) */
--accent: 210 40% 96.1%;
--accent-foreground: 222.2 47.4% 11.2%;

/* Border & Input */
--border: 214.3 31.8% 91.4%;       /* Cinza borda */
--input: 214.3 31.8% 91.4%;

/* Ring (Foco) */
--ring: 222.2 84% 4.9%;

/* Chart Colors */
--chart-1: 12 76% 61%;             /* Laranja */
--chart-2: 173 58% 39%;            /* Azul esverdeado */
--chart-3: 197 37% 24%;            /* Azul escuro */
--chart-4: 43 74% 66%;             /* Amarelo */
--chart-5: 27 87% 67%;             /* Laranja claro */
```

### Uso no Código

```tsx
// Classes Tailwind
<div className="bg-primary text-primary-foreground">
  Texto com cor primária
</div>

<div className="bg-destructive text-destructive-foreground">
  Ação destrutiva
</div>

<div className="bg-muted text-muted-foreground">
  Texto secundário
</div>
```

### Semântica de Cores

| Cor | Uso | Exemplo |
|-----|-----|---------|
| **Primary** | Ações principais, botões primários | "Salvar", "Criar" |
| **Secondary** | Ações secundárias, backgrounds sutis | Cards, sections |
| **Destructive** | Ações irreversíveis, alertas | "Deletar", warnings |
| **Muted** | Textos secundários, placeholders | Descrições, hints |
| **Accent** | Destaques, elementos ativos | Active tabs, hover |

---

## Tipografia

### Fontes

```css
/* Definidas em tailwind.config.ts */
font-family: {
  sans: ["Inter", "sans-serif"],           /* Texto geral */
  display: ["Space Grotesk", "sans-serif"] /* Títulos */
}
```

### Escalas de Tamanho

```tsx
// Títulos
<h1 className="text-4xl font-bold">        {/* 36px */}
<h2 className="text-3xl font-semibold">    {/* 30px */}
<h3 className="text-2xl font-semibold">    {/* 24px */}
<h4 className="text-xl font-medium">       {/* 20px */}
<h5 className="text-lg font-medium">       {/* 18px */}

// Corpo
<p className="text-base">                  {/* 16px - padrão */}
<p className="text-sm">                    {/* 14px */}
<p className="text-xs">                    {/* 12px */}

// Peso
font-normal     /* 400 */
font-medium     /* 500 */
font-semibold   /* 600 */
font-bold       /* 700 */
```

### Exemplo de Hierarquia

```tsx
<div className="space-y-4">
  <h1 className="text-4xl font-bold tracking-tight">
    Título Principal
  </h1>
  
  <h2 className="text-2xl font-semibold">
    Subtítulo
  </h2>
  
  <p className="text-base text-muted-foreground">
    Texto de descrição com cores mais suaves para não competir
    com o conteúdo principal.
  </p>
  
  <p className="text-sm text-muted-foreground">
    Texto auxiliar menor
  </p>
</div>
```

---

## Espaçamento

### Escala de Espaçamento

Baseado em múltiplos de 4px:

```tsx
p-0     /* 0px */
p-1     /* 4px */
p-2     /* 8px */
p-3     /* 12px */
p-4     /* 16px */
p-6     /* 24px */
p-8     /* 32px */
p-10    /* 40px */
p-12    /* 48px */
p-16    /* 64px */
```

### Padrões Comuns

```tsx
// Container de página
<div className="p-4 lg:p-8">

// Card
<div className="p-6">

// Entre seções
<div className="space-y-6">

// Entre elementos relacionados
<div className="space-y-4">

// Entre elementos muito relacionados
<div className="space-y-2">

// Gap em grids
<div className="grid grid-cols-2 gap-4">
```

---

## Componentes

### Button

```tsx
import { Button } from '@/components/ui/button';

// Variantes
<Button variant="default">Default</Button>
<Button variant="destructive">Delete</Button>
<Button variant="outline">Outline</Button>
<Button variant="secondary">Secondary</Button>
<Button variant="ghost">Ghost</Button>
<Button variant="link">Link</Button>

// Tamanhos
<Button size="default">Default</Button>
<Button size="sm">Small</Button>
<Button size="lg">Large</Button>
<Button size="icon">📱</Button>
```

**Quando usar**:
- `default`: Ação principal da página/dialog
- `destructive`: Deletar, remover, cancelar
- `outline`: Ações secundárias
- `ghost`: Ações terciárias, menu items
- `link`: Navegação inline

### Input

```tsx
import { Input } from '@/components/ui/input';

<Input type="text" placeholder="Nome completo" />
<Input type="email" placeholder="email@exemplo.com" />
<Input type="password" placeholder="••••••••" />
<Input type="number" placeholder="0" />
```

### Card

```tsx
import { Card, CardHeader, CardTitle, CardDescription, CardContent, CardFooter } from '@/components/ui/card';

<Card>
  <CardHeader>
    <CardTitle>Título do Card</CardTitle>
    <CardDescription>Descrição opcional</CardDescription>
  </CardHeader>
  <CardContent>
    {/* Conteúdo principal */}
  </CardContent>
  <CardFooter>
    {/* Ações do card */}
  </CardFooter>
</Card>
```

### Dialog (Modal)

```tsx
import { Dialog, DialogTrigger, DialogContent, DialogHeader, DialogTitle, DialogDescription, DialogFooter } from '@/components/ui/dialog';

<Dialog>
  <DialogTrigger asChild>
    <Button>Abrir Dialog</Button>
  </DialogTrigger>
  <DialogContent>
    <DialogHeader>
      <DialogTitle>Título do Dialog</DialogTitle>
      <DialogDescription>
        Descrição opcional do que esse dialog faz
      </DialogDescription>
    </DialogHeader>
    
    {/* Conteúdo */}
    
    <DialogFooter>
      <Button variant="outline">Cancelar</Button>
      <Button>Confirmar</Button>
    </DialogFooter>
  </DialogContent>
</Dialog>
```

### Table

```tsx
import { Table, TableHeader, TableBody, TableHead, TableRow, TableCell } from '@/components/ui/table';

<Table>
  <TableHeader>
    <TableRow>
      <TableHead>Nome</TableHead>
      <TableHead>Email</TableHead>
      <TableHead>Ações</TableHead>
    </TableRow>
  </TableHeader>
  <TableBody>
    {data.map((item) => (
      <TableRow key={item.id}>
        <TableCell>{item.name}</TableCell>
        <TableCell>{item.email}</TableCell>
        <TableCell>
          <Button variant="ghost" size="sm">Editar</Button>
        </TableCell>
      </TableRow>
    ))}
  </TableBody>
</Table>
```

### Toast (Notificações)

```tsx
import { toast } from '@/hooks/use-toast';

// Sucesso
toast({
  title: "Sucesso!",
  description: "Cliente criado com sucesso.",
});

// Erro
toast({
  title: "Erro",
  description: "Não foi possível salvar.",
  variant: "destructive",
});

// Com ação
toast({
  title: "Item removido",
  description: "O item foi movido para a lixeira.",
  action: (
    <Button variant="outline" size="sm">
      Desfazer
    </Button>
  ),
});
```

### Select

```tsx
import { Select, SelectTrigger, SelectValue, SelectContent, SelectItem } from '@/components/ui/select';

<Select onValueChange={setValue}>
  <SelectTrigger>
    <SelectValue placeholder="Selecione..." />
  </SelectTrigger>
  <SelectContent>
    <SelectItem value="opcao1">Opção 1</SelectItem>
    <SelectItem value="opcao2">Opção 2</SelectItem>
    <SelectItem value="opcao3">Opção 3</SelectItem>
  </SelectContent>
</Select>
```

### Badge

```tsx
import { Badge } from '@/components/ui/badge';

<Badge>Default</Badge>
<Badge variant="secondary">Secondary</Badge>
<Badge variant="destructive">Destructive</Badge>
<Badge variant="outline">Outline</Badge>

// Uso comum: status
<Badge variant={status === 'active' ? 'default' : 'secondary'}>
  {status}
</Badge>
```

---

## Padrões de Interface

### Página Padrão

```tsx
import { AppLayout } from '@/components/AppLayout';
import { PageHeader } from '@/components/PageHeader';

export default function MyPage() {
  return (
    <AppLayout>
      <PageHeader 
        title="Título da Página" 
        description="Descrição opcional"
      />
      
      <div className="space-y-6">
        {/* Seções da página */}
        <Card>
          {/* Conteúdo */}
        </Card>
      </div>
    </AppLayout>
  );
}
```

### Formulário Padrão

```tsx
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import * as z from 'zod';

const formSchema = z.object({
  name: z.string().min(3),
  email: z.string().email(),
});

function MyForm() {
  const form = useForm({
    resolver: zodResolver(formSchema),
  });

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
        
        <Button type="submit">Salvar</Button>
      </form>
    </Form>
  );
}
```

### Lista com Ações

```tsx
<div className="space-y-4">
  {/* Header com ação */}
  <div className="flex items-center justify-between">
    <div>
      <h2 className="text-2xl font-semibold">Clientes</h2>
      <p className="text-sm text-muted-foreground">
        Gerencie seus clientes
      </p>
    </div>
    <Button>
      + Novo Cliente
    </Button>
  </div>

  {/* Filtros */}
  <div className="flex gap-2">
    <Input placeholder="Buscar..." className="max-w-sm" />
    <Select>
      <SelectTrigger className="w-[180px]">
        <SelectValue placeholder="Status" />
      </SelectTrigger>
      <SelectContent>
        <SelectItem value="all">Todos</SelectItem>
        <SelectItem value="active">Ativos</SelectItem>
      </SelectContent>
    </Select>
  </div>

  {/* Lista/Tabela */}
  <Card>
    <Table>
      {/* ... */}
    </Table>
  </Card>
</div>
```

### Empty State

```tsx
<div className="flex flex-col items-center justify-center py-12 text-center">
  <div className="rounded-full bg-muted p-3 mb-4">
    <Icon className="h-6 w-6 text-muted-foreground" />
  </div>
  <h3 className="text-lg font-semibold mb-2">
    Nenhum item encontrado
  </h3>
  <p className="text-sm text-muted-foreground mb-4">
    Comece criando seu primeiro item
  </p>
  <Button>
    + Criar Item
  </Button>
</div>
```

### Loading State

```tsx
import { Skeleton } from '@/components/ui/skeleton';

// Card loading
<Card>
  <CardHeader>
    <Skeleton className="h-6 w-1/3" />
    <Skeleton className="h-4 w-2/3" />
  </CardHeader>
  <CardContent>
    <Skeleton className="h-20 w-full" />
  </CardContent>
</Card>

// Table loading
<Table>
  <TableHeader>...</TableHeader>
  <TableBody>
    {[1, 2, 3].map((i) => (
      <TableRow key={i}>
        <TableCell><Skeleton className="h-4 w-full" /></TableCell>
        <TableCell><Skeleton className="h-4 w-full" /></TableCell>
      </TableRow>
    ))}
  </TableBody>
</Table>
```

---

## Responsividade

### Breakpoints

```tsx
// Mobile first approach
sm:   /* 640px  - Tablets pequenos */
md:   /* 768px  - Tablets */
lg:   /* 1024px - Laptops */
xl:   /* 1280px - Desktops */
2xl:  /* 1536px - Telas grandes */
```

### Padrões Responsivos

```tsx
// Layout
<div className="
  grid 
  grid-cols-1        /* Mobile: 1 coluna */
  md:grid-cols-2     /* Tablet: 2 colunas */
  lg:grid-cols-3     /* Desktop: 3 colunas */
  gap-4
">

// Espaçamento
<div className="
  p-4              /* Mobile: 16px */
  lg:p-8           /* Desktop: 32px */
">

// Tipografia
<h1 className="
  text-2xl         /* Mobile: 24px */
  lg:text-4xl      /* Desktop: 36px */
">

// Visibilidade
<div className="hidden md:block">      {/* Esconder em mobile */}
<div className="block md:hidden">      {/* Mostrar só em mobile */}
```

### Layout Responsivo Completo

```tsx
<div className="
  container 
  mx-auto 
  px-4 
  lg:px-8
">
  <div className="
    grid 
    grid-cols-1 
    lg:grid-cols-[250px_1fr]
    gap-6
  ">
    {/* Sidebar */}
    <aside className="
      hidden 
      lg:block 
      w-full
    ">
      {/* Sidebar content */}
    </aside>

    {/* Main content */}
    <main className="
      min-h-screen 
      w-full
    ">
      {/* Page content */}
    </main>
  </div>
</div>
```

---

## Acessibilidade

### Checklist

- [ ] Contraste de cores adequado (WCAG AA)
- [ ] Navegação por teclado funcional
- [ ] Labels em todos os inputs
- [ ] ARIA labels quando necessário
- [ ] Focus visible
- [ ] Textos alternativos em imagens

### Exemplos

```tsx
// Label correto
<Label htmlFor="email">Email</Label>
<Input id="email" type="email" />

// ARIA label
<Button aria-label="Fechar modal">
  <X className="h-4 w-4" />
</Button>

// Alt text
<img src={imageUrl} alt="Logo da empresa" />

// Focus visible
<Button className="
  focus:outline-none 
  focus:ring-2 
  focus:ring-ring 
  focus:ring-offset-2
">
```

---

## Animações

### Transições

```tsx
// Hover
<div className="
  transition-colors 
  hover:bg-accent
">

// Transform
<div className="
  transition-transform 
  hover:scale-105
">

// Multiple
<div className="
  transition-all 
  duration-200 
  ease-in-out
">
```

### Framer Motion

```tsx
import { motion } from 'framer-motion';

<motion.div
  initial={{ opacity: 0, y: 20 }}
  animate={{ opacity: 1, y: 0 }}
  exit={{ opacity: 0, y: -20 }}
  transition={{ duration: 0.2 }}
>
  {/* Content */}
</motion.div>
```

---

## Ícones

### Uso

```tsx
import { Icon } from 'lucide-react';
import { User, Settings, Home, ChevronRight } from 'lucide-react';

// Tamanhos padrão
<User className="h-4 w-4" />   /* 16px - small */
<User className="h-5 w-5" />   /* 20px - default */
<User className="h-6 w-6" />   /* 24px - large */

// Com cor
<User className="h-5 w-5 text-primary" />
<User className="h-5 w-5 text-muted-foreground" />

// Em botões
<Button>
  <Plus className="h-4 w-4 mr-2" />
  Adicionar
</Button>
```

### Ícones Comuns

```tsx
// Navegação
<Home /> <Settings /> <User /> <Menu />

// Ações
<Plus /> <Edit /> <Trash2 /> <Save /> <X />

// Estados
<Check /> <AlertCircle /> <Info /> <AlertTriangle />

// Navegação
<ChevronRight /> <ChevronLeft /> <ChevronDown /> <ChevronUp />

// Outros
<Search /> <Filter /> <Download /> <Upload />
```

---

## Guia Rápido de Classes Tailwind

### Layout

```css
container         /* Container centralizado */
flex             /* Flexbox */
grid             /* Grid */
hidden           /* Display none */
block            /* Display block */
inline-block     /* Display inline-block */
```

### Flexbox

```css
flex-row         /* Direção horizontal */
flex-col         /* Direção vertical */
items-center     /* Align vertical */
justify-center   /* Align horizontal */
justify-between  /* Space between */
gap-4            /* Gap entre items */
```

### Grid

```css
grid-cols-3      /* 3 colunas */
grid-rows-2      /* 2 linhas */
gap-4            /* Gap */
```

### Espaçamento

```css
p-4              /* Padding all sides */
px-4             /* Padding horizontal */
py-4             /* Padding vertical */
m-4              /* Margin all sides */
space-y-4        /* Vertical space entre children */
```

### Tipografia

```css
text-sm          /* 14px */
text-base        /* 16px */
text-lg          /* 18px */
font-bold        /* Bold */
text-center      /* Align center */
```

---

**Mantido por**: Equipe PassadoCar

**Última atualização**: Abril 2026
