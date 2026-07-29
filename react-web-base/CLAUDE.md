# FrontBase — Contexto para IA

> Resumo técnico carregado automaticamente em toda sessão. Para o plano completo de transformação em base whitelabel, ver [docs/sdd/](docs/sdd/) — não reler tudo a cada tarefa, carregar só o documento relevante.

## O que é este projeto

Projeto-base **whitelabel** em React/TypeScript/Vite — ponto de partida para futuros sistemas web do grupo. Contém apenas: tela de Login, tela de Seleção de Empresa, Dashboard pós-login, e a biblioteca de componentes/design system (shadcn/ui + Tailwind). Não tem lógica de negócio de domínio nenhuma — isso é adicionado por cada produto que nascer a partir deste base.

Integra com o **iam-service** (Go, em `../Branchs/iam-service/`) para autenticação, seleção de empresa e dados de dashboard. Contrato exato em [docs/sdd/03-INTEGRACAO-IAM-SERVICE.md](docs/sdd/03-INTEGRACAO-IAM-SERVICE.md).

## Regra inegociável

Este projeto segue **SDD (Spec-Driven Development)**, mesmo método do iam-service (ver `ERP/00-SDD-Framework/01-GUIA-METODOLOGIA-SDD.md`). Se uma regra de negócio necessária para uma tarefa não estiver `✅ CONFIRMADO` em `docs/sdd/`, **parar e perguntar** — nunca assumir. Mudanças de contrato com o iam-service exigem atualizar `docs/sdd/03-INTEGRACAO-IAM-SERVICE.md` e registrar em `docs/sdd/decision-log.md` antes de mexer no código.

## Documentos em `docs/sdd/` (ordem de leitura)

1. [00-ANALISE-ATUAL.md](docs/sdd/00-ANALISE-ATUAL.md) — o que existia antes da limpeza, por quê
2. [01-PLANO-LIMPEZA.md](docs/sdd/01-PLANO-LIMPEZA.md) — arquivo-a-arquivo do que saiu/ficou/foi reescrito
3. [02-PLANO-DESENVOLVIMENTO.md](docs/sdd/02-PLANO-DESENVOLVIMENTO.md) — roadmap SDD (Descoberta → Especificação → Planejamento → Implementação → Evolução) e regra de como estender este base para um novo produto
4. [03-INTEGRACAO-IAM-SERVICE.md](docs/sdd/03-INTEGRACAO-IAM-SERVICE.md) — contrato técnico exato (endpoints, envelope de erro, claims, fluxo login→context-switch→refresh)
5. [decision-log.md](docs/sdd/decision-log.md) — decisões e gaps registrados
6. [features/list-my-companies.md](docs/sdd/features/list-my-companies.md) — proposta de feature pendente no iam-service (gap: sem endpoint para listar empresas do usuário comum)

## Stack

React 18 · TypeScript 5.8 · Vite 5.4 · React Router 6 · TanStack Query 5 · Axios · Zod + React Hook Form · Tailwind + shadcn/ui + Radix · Framer Motion · Vitest + Testing Library.

## Estrutura (pós-limpeza)

`src/api/` (auth, companies, users) → `src/hooks/api/` (useAuth, useCompany) → `src/components/` (shell: AppLayout, AppSidebar, ProtectedRoute, CompanyRequiredRoute, CompanySelector + `ui/` shadcn intocado) → `src/pages/` (LoginPage, SelectCompanyPage, Index/Dashboard, NotFound) → `src/types/`, `src/lib/storage.ts`.

## Autenticação — resumo (ver docs/sdd/03 para contrato completo)

Login (`email`/`password`) devolve só um token de identidade — **sem** empresa/permissões. É preciso um `context-switch` explícito (escolher empresa) para obter um token completo com `tenant_id`/`permissions`. Não existe header `X-Tenant-Id`; o contexto de empresa vive dentro do JWT. Refresh é um endpoint público separado, com rotação (token consumido deixa de valer).

## Ao adicionar um novo produto a partir deste base

Não misturar lógica de domínio em `AppLayout`/`AppSidebar`/`LoginPage` — ver seção "Fase 5 — Evolução" em `docs/sdd/02-PLANO-DESENVOLVIMENTO.md`.
