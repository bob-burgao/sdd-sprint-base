# Changelog

Todas as mudanças notáveis neste projeto serão documentadas neste arquivo.

O formato é baseado em [Keep a Changelog](https://keepachangelog.com/pt-BR/1.0.0/),
e este projeto adere ao [Semantic Versioning](https://semver.org/lang/pt-BR/).

## [Unreleased]

### Planejado
- Navegação dinâmica na sidebar a partir dos módulos ativos da empresa (`GET /companies/me/modules`)
- Tela de seleção de empresa para Global Admin (`GET /companies/paginated`)

## [2.0.0] - 2026-07-16

### Alterado
- Limpeza do projeto para virar o base whitelabel FrontBase: removida toda a lógica de domínio de oficina mecânica (clientes, veículos, funcionários, inventário, serviços, cadastro, estoque)
- Fluxo de autenticação reescrito para o contrato real do `iam-service`: login devolve só token de identidade; seleção de empresa via `context-switch` explícito devolve o token completo com `tenant_id`/permissões

### Mantido
- Sistema de autenticação JWT com refresh token e rotação
- Interface responsiva com shadcn/ui
- Integração com TanStack Query para cache
- Sistema de notificações toast
- Proteção de rotas
- Validação de formulários com Zod
- Testes com Vitest

## [1.0.0] - 2026-04-09

### Adicionado
- Versão inicial do projeto (ainda como sistema de gestão de oficinas mecânicas, descontinuado — ver v2.0.0)

### Tecnologias
- React 18.3.1
- TypeScript 5.8.3
- Vite 5.4.19
- TanStack Query 5.83.0
- React Router 6.30.1
- Tailwind CSS 3.4.17
- shadcn/ui
- Axios 1.13.4

---

## Como Usar Este Changelog

### Tipos de Mudanças

- `Added` (Adicionado) - para novas funcionalidades
- `Changed` (Modificado) - para mudanças em funcionalidades existentes
- `Deprecated` (Descontinuado) - para funcionalidades que serão removidas
- `Removed` (Removido) - para funcionalidades removidas
- `Fixed` (Corrigido) - para correções de bugs
- `Security` (Segurança) - para correções de vulnerabilidades

### Exemplo de Entrada

```markdown
## [2.1.0] - 2026-08-01

### Added
- Página de relatórios com filtros avançados
- Exportação de dados em Excel

### Changed
- Melhorado o desempenho do carregamento do dashboard
- Atualizado o design da página de login

### Fixed
- Corrigido bug na validação de e-mail
- Corrigido erro ao trocar de empresa sem refreshToken

### Security
- Atualizado dependências com vulnerabilidades conhecidas
```

---

## Versionamento

Este projeto segue o [Semantic Versioning](https://semver.org/):

- **MAJOR** (X.0.0): Mudanças incompatíveis com versões anteriores
- **MINOR** (0.X.0): Novas funcionalidades compatíveis
- **PATCH** (0.0.X): Correções de bugs compatíveis

---

[Unreleased]: https://github.com/passadocar/frontbase/compare/v2.0.0...HEAD
[2.0.0]: https://github.com/passadocar/frontbase/releases/tag/v2.0.0
[1.0.0]: https://github.com/passadocar/frontbase/releases/tag/v1.0.0
