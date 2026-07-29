# FrontBase

> Projeto-base whitelabel em React/TypeScript/Vite — ponto de partida para futuros sistemas web do grupo. Contém apenas Login, Seleção de Empresa, Dashboard pós-login e a biblioteca de componentes/design system (shadcn/ui + Tailwind), sem lógica de negócio de domínio.

## 📚 Documentação

**Para desenvolvedores**: Consulte o [Guia do Desenvolvedor](./docs/DEVELOPER_GUIDE.md) completo com:
- Stack tecnológica detalhada
- Estrutura do projeto
- Padrões de desenvolvimento
- Autenticação e API
- Componentes e UI
- Testes e deploy
- Troubleshooting

**Estrutura da API**: Veja [API_STRUCTURE.md](./docs/API_STRUCTURE.md)

**Plano de transformação em base whitelabel (SDD)**: Veja [docs/sdd/](./docs/sdd/), em especial o [contrato de integração com o iam-service](./docs/sdd/03-INTEGRACAO-IAM-SERVICE.md)

## 🚀 Quick Start

### Pré-requisitos

- Node.js >= 18.0.0
- npm

### Instalação

```sh
# Clone o repositório
git clone <YOUR_GIT_URL>

# Entre no diretório
cd FrontBase

# Instale as dependências
npm install

# Inicie o servidor de desenvolvimento
npm run dev
```

O projeto estará disponível em `http://localhost:5173`

## 🛠️ Stack Tecnológica

- **React 18** - Framework UI
- **TypeScript** - Linguagem
- **Vite** - Build tool
- **TanStack Query** - Gerenciamento de estado
- **React Router** - Roteamento
- **shadcn/ui** - Componentes UI
- **Tailwind CSS** - Estilização
- **Axios** - Cliente HTTP
- **Vitest** - Testes

## 📦 Scripts Disponíveis

```bash
npm run dev          # Desenvolvimento (porta 5173)
npm run build        # Build de produção
npm run build:dev    # Build de desenvolvimento
npm run preview      # Preview da build
npm run lint         # Executar linter
npm run test         # Executar testes
npm run test:watch   # Testes em watch mode
```

## 🏗️ Estrutura do Projeto

```
FrontBase/
├── docs/                 # Documentação
│   └── sdd/              # Spec-Driven Development (plano, contrato IAM, decisões)
├── public/               # Arquivos estáticos
├── src/
│   ├── api/             # Integração com API (auth, companies, users)
│   ├── components/      # Componentes React (shell + shadcn/ui)
│   ├── hooks/           # Custom hooks
│   ├── lib/             # Utilitários
│   ├── pages/           # Login, Seleção de Empresa, Dashboard
│   ├── types/           # Tipos TypeScript
│   └── test/            # Configuração de testes
└── ...
```

## 🔐 Autenticação

O sistema integra com o `iam-service` usando JWT:
- Login (`email`/`password`) devolve um token de identidade, sem empresa/permissões
- `context-switch` explícito (seleção de empresa) devolve o token completo com `tenant_id`/permissões
- Refresh token com rotação
- Proteção de rotas (`ProtectedRoute`, `CompanyRequiredRoute`)

Contrato completo em [docs/sdd/03-INTEGRACAO-IAM-SERVICE.md](./docs/sdd/03-INTEGRACAO-IAM-SERVICE.md).

## 🎨 Componentes UI

O projeto usa **shadcn/ui** com componentes totalmente customizáveis:
- Formulários completos
- Tabelas e listas
- Modais e dialogs
- Notificações toast
- E muito mais...

## 📖 Desenvolvimento

### Convenções

- Components: `PascalCase.tsx`
- Hooks: `useCamelCase.ts`
- Types: `camelCase.ts`
- Commits: semânticos (`feat:`, `fix:`, `docs:`, etc)

### Ao adicionar um novo produto a partir deste base

Não misturar lógica de domínio em `AppLayout`/`AppSidebar`/`LoginPage` — ver "Fase 5 — Evolução" em [docs/sdd/02-PLANO-DESENVOLVIMENTO.md](./docs/sdd/02-PLANO-DESENVOLVIMENTO.md).

## 🚢 Deploy

O projeto pode ser deployado em:
- Vercel
- Netlify
- AWS S3 + CloudFront
- GitHub Pages

## 🔗 Links Úteis

- [Guia do Desenvolvedor](./docs/DEVELOPER_GUIDE.md)
- [API Structure](./docs/API_STRUCTURE.md)
- [Plano SDD](./docs/sdd/)
