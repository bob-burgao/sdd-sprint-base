# Spec de Feature: paginação e filtro na tela de Seleção de Empresa (FrontBase)

> Feature do próprio FrontBase. Nasceu junto com a proposta de paginação/filtro em `GET /users/me/companies` (2026-07-16, ver [decision-log.md](decision-log.md) D-6). **Desbloqueada em 2026-07-16** — [my-companies-role-signal.md](my-companies-role-signal.md) confirmada `✅ Implementada` no iam-service (decision-log D-7). **Implementada em 2026-07-16** — Fase 4 concluída, ver decision-log D-8.

- **Módulo**: Seleção de Empresa (Shell do FrontBase)
- **Fase do roadmap relacionada**: evolução da Fase 3 (Login → Seleção de Empresa)
- **Data da solicitação**: 2026-07-16
- **Origem**: `SelectCompanyPage.tsx`/`CompanySelector.tsx` recebem a lista inteira de empresas de uma vez (`companies: CompanyListItem[]`) e renderizam tudo sem paginação nem busca — não escala para Global Admin (todas as empresas do SaaS) nem para usuário comum com muitos vínculos. Contrato do iam-service já resolve isso (`GET /users/me/companies` paginado/filtrável para os dois papéis); falta só o consumo no cliente.

## O que muda

`SelectCompanyPage.tsx`/`CompanySelector.tsx`/`useCompany.ts` deixam de trabalhar com "lista completa em memória, decidida por 403-fallback entre dois endpoints" e passam a:

1. Chamar só `GET /users/me/companies` (via `companiesApi.listMyCompanies`), sempre — nunca mais `GET /companies/paginated` nesta tela. O servidor já decide o dataset certo por papel (ver [my-companies-role-signal.md](my-companies-role-signal.md)).
2. Buscar empresas de forma paginada (página atual + tamanho de página fixo), com navegação simples (anterior/próxima + "página X de Y").
3. Expor um campo de busca com debounce que filtra por nome via `search`, resetando a página para 1 a cada mudança de termo.
4. Usar o mesmo componente/hook para os dois papéis (Global Admin e usuário comum) — a distinção de papel deixou de existir do lado do cliente; o `useCompanySelection` atual (`status: 'loading' | 'global-admin' | 'my-companies' | 'error'`) é substituído por um hook de query paginada simples.

## Regras de negócio

| Regra | Status |
|---|---|
| `useCompanySelection` chama só `companiesApi.listMyCompanies({ page, size, search })` — remove toda a lógica de `paginatedQuery`/`isForbiddenError`/fallback | ✅ CONFIRMADO — consequência direta do contrato unificado |
| Tamanho de página fixo: `10` (mesmo default do backend, sem seletor de tamanho na UI nesta rodada) | 🟡 ASSUMIDO — simplicidade; ajustável depois sem mudança de contrato |
| Busca: input de texto livre, debounce de `400ms` antes de disparar a requisição (nunca filtro em memória sobre uma página já carregada) | 🟡 ASSUMIDO — valor de debounce é escolha de UX, sem impacto de contrato |
| Mudar de página ou digitar na busca reseta a página para `1` quando o termo de busca muda; navegação entre páginas preserva o termo de busca atual | ✅ CONFIRMADO — comportamento padrão esperado de paginação com filtro |
| Regra "empresa única pula a tela" passa a valer para **os dois papéis** (não só usuário comum como antes, decision-log D-3 item 7) — dispara quando `page === 1`, sem `search` ativo, e `totalItems === 1` na resposta | 🟡 ASSUMIDO — supersede D-3 item 7 nesse ponto específico: como o cliente não distingue mais papel sem custo de rede extra (é exatamente o problema que este trabalho eliminou), não há como restringir a regra só ao usuário comum sem reintroduzir uma chamada a mais; o caso "SaaS inteiro com 1 empresa só" que afetaria Global Admin é uma borda rara, documentada aqui como aceita |
| Estado de página/busca não persiste entre navegações (sair da tela e voltar começa do zero, página 1, busca vazia) | 🟡 ASSUMIDO — suposição inicial, mais simples |
| Empresas inativas (`status !== "active"`) continuam com badge "Desativada", igual hoje | ✅ CONFIRMADO — não muda, só a fonte dos dados passa a ser paginada |
| Lista vazia (0 resultados) mostra mensagem apropriada — diferencia "sem nenhuma empresa" (sem busca ativa) de "nenhum resultado para a busca" (com busca ativa) | ✅ CONFIRMADO — UX mínima esperada |

## Plano técnico

### 1. `src/types/company.ts` — sem mudanças

`CompanyListItem`/`CompanyPaginatedResponse` já têm o shape exato do novo contrato — nenhum tipo novo.

### 2. `src/api/companies.ts`

```ts
listPaginated: (params?: { page?: number; size?: number; search?: string }): Promise<CompanyPaginatedResponse> => {
  return apiClient.get<CompanyPaginatedResponse>('/v1/companies/paginated', { params });
},

listMyCompanies: (params?: { page?: number; size?: number; search?: string }): Promise<CompanyPaginatedResponse> => {
  return apiClient.get<CompanyPaginatedResponse>('/v1/users/me/companies', { params });
},
```

`listMyCompanies` muda de `(): Promise<CompanyListItem[]>` para aceitar `params` e devolver `CompanyPaginatedResponse` — atualizar o comentário da função (não devolve mais `[]` "cego" para Global Admin, ver [my-companies-role-signal.md](my-companies-role-signal.md)). `listPaginated` ganha `search` de forma aditiva (não usado por esta tela, mas mantém os dois endpoints com a mesma capacidade de busca).

### 3. `src/hooks/api/useCompany.ts`

Remove a lógica de duas queries com fallback por `403` e a interface `CompanySelectionResult` (`status: 'loading' | 'global-admin' | 'my-companies' | 'error'`). `useCompanySelection` vira uma query paginada simples:

```ts
export interface UseCompanySelectionParams {
  page: number;
  size: number;
  search?: string;
}

export const useCompanySelection = ({ page, size, search }: UseCompanySelectionParams) => {
  return useQuery({
    queryKey: ['companies', 'mine', { page, size, search: search || undefined }],
    queryFn: () => companiesApi.listMyCompanies({ page, size, search: search || undefined }),
    enabled: tokenStorage.isTokenValid(),
    placeholderData: keepPreviousData, // evita flicker ao trocar de página/busca
  });
};
```

Remove o import de `isForbiddenError` (deixa de ser usado aqui — continua existindo em `src/lib/errors.ts`, usado por `isSessionExpiredError`). Adiciona `keepPreviousData` ao import de `@tanstack/react-query`.

### 4. Novo `src/hooks/useDebouncedValue.ts`

Hook genérico, reutilizável fora do contexto de empresas:

```ts
import { useEffect, useState } from 'react';

export function useDebouncedValue<T>(value: T, delayMs = 400): T {
  const [debounced, setDebounced] = useState(value);

  useEffect(() => {
    const timer = setTimeout(() => setDebounced(value), delayMs);
    return () => clearTimeout(timer);
  }, [value, delayMs]);

  return debounced;
}
```

### 5. `src/pages/SelectCompanyPage.tsx`

- Estado local: `page` (`useState(1)`), `search` (`useState('')`), `debouncedSearch = useDebouncedValue(search)`.
- `useEffect` que reseta `page` para `1` quando `debouncedSearch` muda (não no primeiro render).
- `const PAGE_SIZE = 10;`
- `const selection = useCompanySelection({ page, size: PAGE_SIZE, search: debouncedSearch });`
- Deriva: `companies = selection.data?.data ?? []`, `totalPages = selection.data?.totalPages ?? 1`, `totalItems = selection.data?.totalItems ?? 0`.
- `isSingleCompany = page === 1 && !debouncedSearch && totalItems === 1` — substitui `isSingleMyCompany`; mesmo `useEffect`/`autoSelectedRef` de hoje para disparar `contextSwitch.mutate(companies[0].id)`.
- Estados de loading/erro via `selection.isLoading`/`selection.isError` (react-query), no lugar do `status` customizado atual.
- Tela cheia de loading (spinner) só em `selection.isLoading` (primeira carga) ou `contextSwitch.isPending` ou `isSingleCompany`; troca de página/busca usa `selection.isFetching` para um indicador sutil (ex: opacidade reduzida na lista), sem substituir a tela inteira por um spinner.
- Passa para `CompanySelector`: `companies`, `search`, `onSearchChange={setSearch}`, `page`, `totalPages`, `onPageChange={setPage}`, `isFetching={selection.isFetching}`, além dos props que já existem (`onSelect`, `isSubmitting`).

### 6. `src/components/CompanySelector.tsx`

Novos props: `search: string`, `onSearchChange: (value: string) => void`, `page: number`, `totalPages: number`, `onPageChange: (page: number) => void`, `isFetching?: boolean`.

- Campo de busca (`ui/input`) acima da lista, `placeholder="Buscar empresa..."`, `value={search}`, `onChange={(e) => onSearchChange(e.target.value)}`.
- Lista de empresas como hoje (sem mudança na renderização de cada item/badge).
- Estado vazio: se `companies.length === 0`, mostrar "Nenhuma empresa encontrada para a busca" quando `search` não for vazio, ou a mensagem genérica atual de "nenhuma empresa disponível" (hoje em `SelectCompanyPage.tsx`) quando for.
- Pager abaixo da lista (só quando `totalPages > 1`): botões "Anterior"/"Próxima" (`ui/button`, `variant="outline"`, `size="sm"`), desabilitados respectivamente em `page === 1`/`page === totalPages`, com texto central "Página {page} de {totalPages}".

### 7. Sem mudanças em `CompanyRequiredRoute.tsx`, `useContextSwitch`, `tokenStorage`

Nenhum desses depende do shape antigo de `useCompanySelection`.

## Impacto

- **Arquivos afetados**: `src/api/companies.ts`, `src/hooks/api/useCompany.ts`, `src/pages/SelectCompanyPage.tsx`, `src/components/CompanySelector.tsx`, novo `src/hooks/useDebouncedValue.ts`
- **Quebra contrato existente do FrontBase?**: sim, internamente — `useCompanySelection` muda de assinatura e shape de retorno; único consumidor hoje é `SelectCompanyPage.tsx`, atualizado na mesma leva
- **Depende de**: [my-companies-role-signal.md](my-companies-role-signal.md) — ✅ resolvida, sem bloqueio

## Critério de aceite

- [x] Tela de Seleção de Empresa lista empresas em páginas de 10, sem carregar tudo de uma vez
- [x] Campo de busca filtra por nome (razão social ou fantasia), com debounce, via servidor (`search` na query string)
- [x] Trocar de página preserva o termo de busca; mudar a busca volta para a página 1
- [x] "Empresa única pula a tela" funciona para os dois papéis quando `totalItems === 1` na primeira página sem busca
- [x] Empresas inativas continuam sinalizadas visualmente como hoje
- [x] Estado vazio diferencia "sem empresas" de "sem resultado para a busca"
- [x] `npx tsc --noEmit -p tsconfig.app.json`, `npm run lint` e `npm run build` rodam limpos
- [x] Teste manual: usuário comum com >10 empresas (paginação), usuário comum com 1 empresa (auto-seleção), Global Admin (lista completa do SaaS paginada), busca por nome parcial nos dois papéis

## Status de implementação

`✅ Implementada` no FrontBase (2026-07-16). Plano técnico executado seção a seção, sem desvios: `src/api/companies.ts`, `src/hooks/api/useCompany.ts`, novo `src/hooks/useDebouncedValue.ts`, `src/pages/SelectCompanyPage.tsx`, `src/components/CompanySelector.tsx`. `npx tsc --noEmit -p tsconfig.app.json`, `npm run lint` (só os mesmos warnings/erros pré-existentes em `components/ui/*`, intocado) e `npm run build` rodaram limpos. Teste manual via Playwright headless contra o iam-service real (porta 3000), cobrindo os 4 cenários pedidos + os dois estados vazios — ver [decision-log.md](../decision-log.md) D-8 para o detalhe de cada cenário e dos dados de teste usados.
