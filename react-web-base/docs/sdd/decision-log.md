# Decision Log: FrontBase (projeto-base whitelabel)

> Registro append-only de decisões tomadas durante a transformação do "PassadoCar Mechanics Hub" em projeto-base whitelabel integrado ao iam-service. Formato conforme `00-SDD-Framework/03-templates/05-decision-log.md`.

### D-1 — Gap: sem endpoint para listar empresas do usuário comum (2026-07-15)

**Contexto**: ao planejar a integração real da tela "Seleção de Empresa" com o iam-service, identificado que o fluxo de auth (`login` → `context-switch`) exige que o cliente já saiba o `company_id` de destino para trocar de contexto. Nenhuma spec em `docs/features/` lista as empresas vinculadas a um usuário comum (a única listagem existente, `find-companies-paginated.md`, é restrita a Global Admin e lista *todas* as empresas do SaaS).

**Decisão**: registrar o gap e propor uma nova feature (`list-my-companies`) ao iam-service, em vez de assumir um comportamento. Documento da proposta: [features/list-my-companies.md](features/list-my-companies.md). Perguntado ao dono do produto do FrontBase, que confirmou esse caminho (não simplificar para "só Global Admin").

**Alternativas consideradas**: (a) simplificar a base para só suportar o fluxo de Global Admin nesta rodada — rejeitada; (b) assumir algum endpoint existente cobre isso — descartada após checar todas as specs de `docs/features/` do iam-service.

**Impacto**: [02-PLANO-DESENVOLVIMENTO.md](02-PLANO-DESENVOLVIMENTO.md) (tela de Seleção de Empresa fica com integração parcial até a spec ser aprovada/implementada), `src/api/companies.ts` (`listMyCompanies()` isolado como stub).

**Reverte/altera**: nenhuma decisão anterior (primeira entrada deste log).

---

### D-2 — Execução da limpeza de arquivos (resolvida 2026-07-16)

**Contexto**: [01-PLANO-LIMPEZA.md](01-PLANO-LIMPEZA.md) lista ~38 arquivos para remoção e ~14 para reescrita. O diretório não tem controle de versão (git) — exclusões são irreversíveis sem um snapshot prévio.

**Decisão**: ✅ execução concluída em 2026-07-16 (Fase 3, passo 9), seguindo à risca as tabelas de `01-PLANO-LIMPEZA.md`. Removidos os ~38 arquivos de domínio oficina (`src/api/{clients,vehicles,employees,inventory,services,entityBindings,vehicleBindings}.ts`, hooks equivalentes, `src/components/{ClientActionsMenu,ClientMetricsCard,ClientSearchInput}.tsx`, `src/pages/{cadastro,estoque}/*`, `src/data/mockData.ts` + diretório, `src/types/models.ts`, `src/lib/formatters/{documents,phones}.ts`, 6 docs de domínio). `src/api/index.ts` reescrito para só `authApi`/`companiesApi`/`usersApi`/`apiClient`. `PaginatedResponse` removido de `src/types/api.ts` (confirmado órfão após a limpeza — `CompanyPaginatedResponse` em `src/types/company.ts` é o tipo real usado). Docs técnicos (`DEVELOPER_GUIDE.md`, `API_STRUCTURE.md`, `ARCHITECTURE.md`, `README.md` raiz e `docs/README.md`) reescritos para refletir o contrato real de auth (login/context-switch/refresh), removendo exemplos de domínio oficina e do fluxo de auth antigo (username/tenant/X-Tenant-Id). `STYLE_GUIDE.md`/`QUICK_START.md`/`CONTRIBUTING.md`/`CHANGELOG.md` revisados (nome do projeto, sem mudar estrutura). Textos hardcoded de oficina trocados por texto neutro em `src/pages/LoginPage.tsx` ("Sistema de Gestão para Oficinas Mecânicas" → "Acesse sua conta") e `src/components/AppSidebar.tsx` ("Mecânicas OS" → "Painel"); `index.html` (título/meta OG, incluindo referências ao Lovable) também ajustado por conter o mesmo tipo de texto de domínio, embora não estivesse na tabela original — arquivo não coberto por `01-PLANO-LIMPEZA.md`, tratado como extensão de baixo risco do mesmo item já aprovado, não uma decisão nova.

`npx tsc --noEmit -p tsconfig.app.json`, `npm run lint` (só warnings pré-existentes em `components/ui/*`, intocado por decisão do plano) e `npm run build` rodaram limpos. Teste manual end-to-end via Playwright headless contra o iam-service real (porta 3000): usuário comum (`john.doe@example.com`, empresa única "Empresa Teste", auto-seleção) e Global Admin (`admin@passadocar.com.br`, escolha entre "Empresa 2 Teste"/"Empresa Teste") — ambos completaram login → seleção de empresa → dashboard → logout com sucesso, `localStorage` limpo no logout, sem rotas mortas para `/cadastro`/`/estoque`.

Esse teste expôs um bug real em `src/api/client.ts` (fora da tabela do passo 9, mas corrigido no mesmo commit por ser trivial e descoberto durante a verificação exigida): o interceptor de resposta tratava qualquer `401` de `POST /auth/login` (ex: senha errada) como "sessão expirada", disparando `tokenStorage.clearAll()` + `window.location.href = '/login'` (reload completo da página) — isso apagava o formulário e impedia o toast de erro (`useAuth`'s `onError`) de sequer renderizar. Corrigido para que `401` de `/auth/login` e `/auth/refresh` sempre propaguem o erro ao chamador, sem hard redirect — o redirect automático continua existindo, mas só para o caso real de sessão expirada (refresh que falha para uma rota de negócio qualquer).

**Impacto**: todo `src/` e `docs/` do FrontBase; `src/api/client.ts` (fix do interceptor); `index.html`.

---

### D-3 — Implementação dos passos 1-6 da Fase 3 (Login → Seleção de Empresa) (2026-07-16)

**Contexto**: implementação em camadas do fluxo de Autenticação (tipos → api client/módulos → storage → hooks → componentes → páginas), sem avançar para Shell/Rotas/Limpeza (passos 7-9). Registro dos trade-offs tomados no caminho.

**Decisões**:

1. **`npx tsc --noEmit` na raiz não checa nada** — `tsconfig.json` é solution-style (`"files": []`, só `references`), então rodar `tsc` nele sozinho retorna sucesso vazio sem checar um único arquivo. O comando correto é `npx tsc --noEmit -p tsconfig.app.json`. Também corrigido `"ignoreDeprecations": "6.0"` → `"5.0"` em `tsconfig.json`/`tsconfig.app.json` — valor inválido para o TypeScript 5.8.3 instalado (`error TS5103`), quebrava `tsc` incondicionalmente antes mesmo de chegar a checar arquivos. Sem essa correção não era possível rodar a verificação de tipos pedida a cada camada.
2. **`useAuth()`/`tokenStorage` reescritos sem shim de compatibilidade com o fluxo antigo de tenant.** `AppLayout.tsx`, `AppSidebar.tsx`, `TenantRequiredRoute.tsx`, `TenantSelector.tsx`, `SelectTenantPage.tsx`, `useTenant.ts`/`useTenants.ts` (passos 7-9, fora de escopo desta rodada) dependiam de campos que só faziam sentido no modelo antigo (`isGlobalAdmin`, `activeTenantId`, `setSelectedTenant`, `tokenStorage.getTenantId()`) — nenhum tem fonte real no contrato do iam-service sem `GET /users/me` (fora de escopo, round do Dashboard). Manter esses campos "vivos" via shim exigiria reintroduzir a própria suposição de contrato errada que este trabalho existe para eliminar (guardar `is_global_admin` solto, decidir tenant no client). Optado por deixar esses arquivos com erro de compilação até os passos 7-9, em vez de shimar — ver nota em [02-PLANO-DESENVOLVIMENTO.md](02-PLANO-DESENVOLVIMENTO.md) Fase 3.
3. **`src/api/index.ts`, `src/types/api.ts` e `src/lib/errors.ts` alterados só de forma aditiva** (novos exports/tipos/helpers acrescentados, nada removido) para não quebrar os módulos de domínio oficina (`clients.ts`, `vehicles.ts`, etc.) que ainda são consumidos por telas não tocadas nesta rodada e só saem no passo 9.
4. **`CompanyRequiredRoute.tsx`/`CompanySelector.tsx`/`SelectCompanyPage.tsx` criados como arquivos novos**, em vez de renomear `TenantRequiredRoute.tsx`/`TenantSelector.tsx`/`SelectTenantPage.tsx` no lugar — `App.tsx` (não deve ser tocado nesta rodada) ainda importa os arquivos antigos pelo nome antigo para as rotas de domínio oficina que continuam de pé até o passo 9.
5. **Sem `usersApi`/`types/user.ts` nesta rodada** — a tela de Seleção de Empresa não tem como saber de antemão se o usuário é Global Admin sem `GET /users/me` (fora de escopo). Resolvido tentando `GET /companies/paginated` (`companiesApi.listPaginated`) primeiro; um `403` (guarda `RequireGlobalAdmin()`) é o sinal para cair no caminho de usuário comum (`companiesApi.listMyCompanies()`, stub do gap D-1). Ver `useCompanySelection` em `src/hooks/api/useCompany.ts`.
6. **Sem endpoint de logout** — `POST /api/v1/auth/logout` não está confirmado em nenhuma spec do iam-service (03-INTEGRACAO-IAM-SERVICE.md não lista esse endpoint). `useAuth().logout()` faz só limpeza client-side (`tokenStorage.clearAll()` + `queryClient.clear()` + navegação para `/login`), sem chamar API.
7. **Regra "empresa única pula a tela" aplicada só ao caminho de usuário comum** (`companiesApi.listMyCompanies()`), não ao caminho Global Admin — Global Admin não tem "vínculo", pode acessar qualquer empresa do SaaS, então escolher é sempre uma ação explícita dele. Como o stub de `listMyCompanies()` hoje sempre devolve `[]` (gap D-1), esse caminho de auto-seleção fica implementado mas inalcançável até o endpoint real existir — decisão de produto a confirmar quando a feature `list-my-companies` for aprovada.

**Impacto**: `src/types/auth.ts`, `src/types/company.ts`, `src/types/api.ts`, `src/api/client.ts`, `src/api/auth.ts`, `src/api/companies.ts`, `src/api/index.ts`, `src/lib/storage.ts`, `src/lib/errors.ts`, `src/hooks/api/useAuth.ts`, `src/hooks/api/useCompany.ts`, `src/components/CompanyRequiredRoute.tsx`, `src/components/CompanySelector.tsx`, `src/pages/LoginPage.tsx`, `src/pages/SelectCompanyPage.tsx`, `tsconfig.json`, `tsconfig.app.json`.

**Reverte/altera**: nenhuma decisão anterior.

---

### D-4 — Gap D-1 resolvido: `GET /users/me/companies` implementado no iam-service (2026-07-16)

**Contexto**: verificação pontual pedida pelo dono do produto — checar se a regra de negócio "Global Admin consome `GET /companies/paginated`, usuário comum consome outro endpoint de listagem própria" já existe de fato, antes de qualquer correção. Achado: `Branchs/iam-service/docs/features/list-my-companies.md` está com status `✅ Implementada` (2026-07-16) — o gap D-1 foi fechado do lado do iam-service, mas `src/api/companies.ts#listMyCompanies()` no FrontBase continuava como stub (`Promise.resolve([])`), desatualizado em relação ao backend real.

**Decisão**: implementar `companiesApi.listMyCompanies()` como chamada real a `GET /v1/users/me/companies`. **Não alterar** `useCompanySelection` (`src/hooks/api/useCompany.ts`) — a estratégia de tentar `GET /companies/paginated` primeiro e cair para `listMyCompanies()` só em `403` continua sendo a forma correta de decidir qual caminho usar, porque o próprio contrato do iam-service faz `GET /users/me/companies` devolver `200 []` para Global Admin **sem consultar o banco** (ver `Service.ListMyCompanies` em `list-my-companies.md`), então uma lista vazia nessa rota é ambígua (Global Admin vs. usuário comum sem vínculo) e não serve para decidir a rota sozinha.

**Alternativas consideradas**: (a) checar `is_global_admin` no cliente antes de escolher o endpoint — rejeitada, esse campo só existe depois de `GET /users/me`, fora de escopo da tela de Seleção de Empresa (seria antecipar uma chamada de API só para decidir qual outra chamada fazer, sem necessidade, já que o fallback por `403` resolve o mesmo problema com uma chamada a menos no caminho comum). (b) inverter a ordem (tentar `listMyCompanies` primeiro) — rejeitada, pela ambiguidade de lista vazia explicada acima.

**Impacto**: `src/api/companies.ts` (`listMyCompanies()` deixa de ser stub), [03-INTEGRACAO-IAM-SERVICE.md](03-INTEGRACAO-IAM-SERVICE.md) (seção "Seleção de Empresa" atualizada), [features/list-my-companies.md](features/list-my-companies.md) (marcar integração do FrontBase como concluída).

**Reverte/altera**: fecha o gap registrado em D-1 (a decisão de D-1 de tratar como stub isolado continua válida como padrão — só a implementação interna da função muda, nada que a consome).

---

### D-5 — Proposta ao iam-service: economizar a request "desperdiçada" da tela de Seleção de Empresa (2026-07-16)

**Contexto**: usuário notou que todo usuário comum (a maioria da base) paga 2 requisições sequenciais na tela de Seleção de Empresa — `GET /companies/paginated` sempre falha com `403` para ele, e só então `GET /users/me/companies` é chamado (ver `useCompanySelection`, `src/hooks/api/useCompany.ts`). Pediu para avaliar 2 alternativas client-side: (1) decodificar o JWT de identidade para ler `is_global_admin` das claims antes de escolher o endpoint; (2) chamar `GET /users/me` antecipadamente para o mesmo fim.

**Análise**: contagem de requisições por abordagem — atual (403-fallback): 1 para Global Admin, 2 para usuário comum. Opção 2 (`GET /users/me` antecipado): 2 para Global Admin, 2 para usuário comum — **não economiza nada** no caminho comum e piora o caminho do Global Admin; é a mesma alternativa (a) já avaliada e rejeitada em D-4, e a análise confirma que a rejeição estava certa. Opção 1 (decodificar JWT): 1 para Global Admin, **1** para usuário comum — é a única que economiza de verdade, mas contraria a regra já registrada duas vezes em `03-INTEGRACAO-IAM-SERVICE.md` ("o cliente não decodifica o JWT").

**Decisão**: não reverter a regra de não decodificar JWT no cliente nem adotar a Opção 2 (que não traz ganho real). Em vez disso, registrar o problema como um gap de contrato e propor ao `iam-service` resolver a ambiguidade na origem: `GET /users/me/companies` passa a devolver a lista completa de empresas quando quem chama é Global Admin (em vez de `200 []` "sem consultar o banco"), eliminando a necessidade de dois endpoints/duas chamadas do lado do cliente. Documento da proposta: [features/my-companies-role-signal.md](features/my-companies-role-signal.md).

**Alternativas consideradas**: (a) decodificar o JWT no cliente — rejeitada, contraria regra já registrada no contrato (`03-INTEGRACAO-IAM-SERVICE.md`), reversão exigiria atualizar o contrato antes de mexer no código, e não foi o caminho escolhido pelo usuário; (b) chamar `GET /users/me` antecipadamente — rejeitada, mesma alternativa (a) de D-4, confirmado matematicamente que não economiza requisição nenhuma no caminho comum e piora o caminho do Global Admin; (c) manter como está sem propor nada — descartada, pois a proposta ao iam-service resolve o problema na raiz sem custo para o FrontBase.

**Impacto**: nenhuma mudança de código nesta rodada — `useCompanySelection` continua com a estratégia atual até o iam-service confirmar/implementar a proposta. Novo arquivo [features/my-companies-role-signal.md](features/my-companies-role-signal.md).

**Reverte/altera**: nenhuma decisão anterior (mantém D-4 válida; complementa com uma proposta de melhoria futura).

---

### D-6 — Paginação e filtro na tela de Seleção de Empresa (2026-07-16)

**Contexto**: ao acrescentar necessidades à proposta D-5, o usuário pediu para incluir paginação e filtro na regra de `GET /users/me/companies` recém-proposta (já que, na Variante A, o endpoint passaria a poder devolver todas as empresas do SaaS para Global Admin — uma lista potencialmente grande, sem paginação hoje) e para criar uma feature companheira no FrontBase que ajuste `SelectCompanyPage.tsx`/`CompanySelector.tsx` para consumir essa listagem de forma paginada e filtrável.

**Decisão**: (1) [features/my-companies-role-signal.md](features/my-companies-role-signal.md) atualizada com uma seção de paginação/filtro — `page`/`size`/`search` como parâmetros opcionais, resposta passando a reaproveitar o envelope `CompanyPaginatedResponse` (já usado por `GET /companies/paginated`) em vez do array simples atual, para os dois papéis (Global Admin e usuário comum); registrado que isso é uma quebra de contrato adicional (afeta também o caminho hoje em produção do usuário comum) e que precisa de decisão própria sobre se `GET /companies/paginated` também ganha `search`. (2) Nova proposta [features/select-company-pagination-filter.md](features/select-company-pagination-filter.md) para o próprio FrontBase, cobrindo o ajuste de UI/hooks (`SelectCompanyPage.tsx`, `CompanySelector.tsx`, `useCompanySelection`) para consumir a API paginada — marcada explicitamente como **bloqueada** pela implementação da proposta (1) no iam-service, sem código escrito nesta rodada.

**Alternativas consideradas**: (a) paginar/filtrar só no cliente sobre a lista já carregada — rejeitada, não resolve o problema de escala para Global Admin (lista completa do SaaS ainda precisaria ser transferida por inteiro numa única resposta); (b) implementar a UI do FrontBase desde já, mockando a paginação — rejeitada, a API real ainda não existe nesse formato, geraria trabalho descartável.

**Impacto**: nenhuma mudança de código nesta rodada — apenas documentação (duas specs de proposta/feature). `select-company-pagination-filter.md` não deve ser codificada antes de `my-companies-role-signal.md` estar implementada no iam-service.

**Reverte/altera**: nenhuma decisão anterior; estende D-5.

---

### D-7 — `my-companies-role-signal.md` implementada no iam-service: docs do FrontBase sincronizados, `select-company-pagination-filter.md` desbloqueada (2026-07-16)

**Contexto**: o dono do produto confirmou, com as specs reais do `iam-service` (`list-my-companies.md`, `my-companies-role-signal.md`, `IAM_System_Requirements.md`, `implementation-sequence.md`), que a proposta de D-5/D-6 foi aprovada (Variante A) e implementada — decision-log `D-28` daquele repositório, reabrindo parte de `D-27`. `GET /api/v1/users/me/companies` deixou de devolver `200 []` para Global Admin e virou um único endpoint paginado/filtrável (`page`/`size` default `10`/máximo `100`, `search` por `corporate_name`/`trade_name`) para os dois papéis, devolvendo o mesmo envelope `CompanyPaginatedResponse` já usado por `GET /companies/paginated` (que também ganhou `search`, de forma aditiva). Erros sem código novo: `COMPANY_019` (caminho Global Admin, herdado) e `COMPANY_065` (caminho usuário comum).

**Decisão**: sincronizar a documentação do FrontBase com o contrato confirmado, sem tocar em código nesta rodada:

1. [03-INTEGRACAO-IAM-SERVICE.md](03-INTEGRACAO-IAM-SERVICE.md) — seção "Seleção de Empresa" reescrita: remove a estratégia de `403`-fallback entre dois endpoints, documenta o endpoint único paginado/filtrável e os novos parâmetros/resposta.
2. [features/my-companies-role-signal.md](features/my-companies-role-signal.md) — atualizada de "proposta" para `✅ Implementada` no iam-service, com os valores confirmados (`size` default `10`/máximo `100`, códigos de erro reaproveitados), e nota explícita de que a integração do lado do FrontBase é o próximo passo.
3. [features/select-company-pagination-filter.md](features/select-company-pagination-filter.md) — desbloqueada (dependência resolvida) e reescrita com um plano técnico completo, arquivo a arquivo (`src/api/companies.ts`, `src/hooks/api/useCompany.ts`, novo `src/hooks/useDebouncedValue.ts`, `src/pages/SelectCompanyPage.tsx`, `src/components/CompanySelector.tsx`), pronta para a Fase 4. Resolvida, como parte deste desbloqueio, a regra "empresa única pula a tela" para passar a valer também para Global Admin (supersede D-3 item 7 nesse ponto específico) — como o cliente não distingue mais papel sem reintroduzir uma chamada de rede extra (o problema que D-5/D-6/D-7 existem para eliminar), não há como manter a restrição só ao usuário comum; o caso de borda (SaaS inteiro com 1 empresa) foi documentado como aceito.

**Alternativas consideradas**: (a) manter `select-company-pagination-filter.md` bloqueada até uma dupla checagem manual contra o repositório do iam-service — descartada, as 4 specs fornecidas pelo dono do produto já são a confirmação necessária; (b) já implementar o código nesta mesma rodada — descartada, o pedido explícito foi deixar os documentos prontos primeiro e só então iniciar a implementação como um passo separado.

**Impacto**: nenhuma mudança de código — `03-INTEGRACAO-IAM-SERVICE.md`, `features/my-companies-role-signal.md`, `features/select-company-pagination-filter.md`.

**Reverte/altera**: fecha D-5/D-6 (proposta aprovada e implementada do lado do iam-service); revisa D-3 item 7 no ponto específico da regra "empresa única pula a tela" para Global Admin (ver item 3 da decisão acima) — o restante de D-3 continua válido.

---

### D-8 — `select-company-pagination-filter.md` implementada (Fase 4) (2026-07-16)

**Contexto**: com D-7 desbloqueando a feature, executado o plano técnico seção a seção, sem desvios em relação ao documento aprovado.

**Decisão**: implementado exatamente como planejado:

1. `src/api/companies.ts` — `listMyCompanies(params)` passa a aceitar `{ page?, size?, search? }` e devolver `CompanyPaginatedResponse` (era `(): Promise<CompanyListItem[]>`); `listPaginated(params)` ganha `search`, aditivo. Import de `CompanyListItem` removido do arquivo (deixou de ser usado ali).
2. `src/hooks/api/useCompany.ts` — `useCompanySelection` deixou de ter duas queries com fallback por `403`; vira uma query paginada simples (`UseCompanySelectionParams { page, size, search? }`), com `keepPreviousData` para evitar flicker. Removida a interface `CompanySelectionResult` e o import de `isForbiddenError` (que continua existindo em `src/lib/errors.ts`, ainda usado por outros pontos).
3. Novo `src/hooks/useDebouncedValue.ts` — hook genérico, exatamente como especificado.
4. `src/pages/SelectCompanyPage.tsx` — estado local `page`/`search`, `debouncedSearch` via `useDebouncedValue`, reset de página para `1` quando a busca muda (guardado contra o primeiro render com `isFirstRender` ref, para não resetar a página à toa no mount). `isSingleCompany` substitui `isSingleMyCompany`, agora válido para os dois papéis. Estados de loading/erro via `selection.isLoading`/`selection.isError`. Ponto não detalhado no plano técnico (decisão de implementação, não regra de negócio nova): o componente `CompanySelector` passou a ser sempre renderizado quando não há erro — inclusive com `companies.length === 0` — e assumiu sozinho a responsabilidade de escolher a mensagem de estado vazio (usuário sem nenhuma empresa vs. busca sem resultado), em vez de dividir essa decisão entre a página e o componente; assim o campo de busca continua visível mesmo quando o usuário não tem nenhuma empresa vinculada, permitindo tentar buscar mesmo nesse estado. Não achei isso incompatível com a spec (item 6 do plano técnico já descreve as duas mensagens como responsabilidade do `CompanySelector`) — registrado aqui por não estar 100% explícito no documento original.
5. `src/components/CompanySelector.tsx` — campo de busca (`ui/input`), lista inalterada, estado vazio com as duas mensagens (com/sem busca), pager "Anterior"/"Próxima" com "Página X de Y", só quando `totalPages > 1`. Indicador sutil de `isFetching` via `opacity-60` na lista durante troca de página/busca.

**Verificação**: `npx tsc --noEmit -p tsconfig.app.json`, `npm run lint` (2 erros/7 warnings pré-existentes, todos em `components/ui/*`, arquivo intocado por este trabalho — mesma situação já registrada em D-2) e `npm run build` rodaram limpos.

**Teste manual**: iam-service real (Postgres/Redis via docker-compose já em execução, API subida localmente com `go run ./cmd/api/api.go`) + FrontBase (`npm run dev`), dirigido via Playwright headless (não havia `chromium-cli` disponível neste ambiente; Playwright + Chromium instalados ad-hoc no diretório de scratchpad, fora do repositório). Para o cenário "usuário comum com >10 empresas", os dados de seed existentes (`db/seed_demo_data.sql` do iam-service) não cobriam esse caso — criado, via SQL direto (sem alterar nenhum arquivo do repositório iam-service), um usuário e 12 empresas temporários só para o teste, todos removidos do banco ao final do teste. Cenários cobertos, todos com sucesso e sem erros de console:

- Usuário comum com 12 empresas: página 1 de 2 (10 itens) → "Próxima" → página 2 de 2 (2 itens); busca por nome parcial filtra corretamente e reseta para página 1; busca sem resultado mostra "Nenhuma empresa encontrada para a busca".
- Usuário comum com 1 empresa vinculada (`diego.frota@passadocar.com.br`): pulou a tela de seleção automaticamente, chegou direto na `/` (Dashboard).
- Global Admin (`admin@passadocar.com.br`): lista paginada do SaaS inteiro (mesmo dataset de `GET /companies/paginated`, agora incluindo as 12 empresas temporárias do cenário acima, o que também exercitou o pager nesse papel); busca por nome parcial funcionando.
- Usuário sem nenhuma empresa vinculada (`isabela.semempresa@passadocar.com.br`): mensagem genérica "Você ainda não tem nenhuma empresa disponível" (sem busca ativa).

**Alternativas consideradas**: nenhuma — implementação seguiu o plano técnico já aprovado em D-7, sem decisões de arquitetura novas além do ponto 4 acima (responsabilidade do estado vazio dentro de `CompanySelector`).

**Impacto**: `src/api/companies.ts`, `src/hooks/api/useCompany.ts`, novo `src/hooks/useDebouncedValue.ts`, `src/pages/SelectCompanyPage.tsx`, `src/components/CompanySelector.tsx`, `docs/sdd/features/select-company-pagination-filter.md` (status atualizado para `✅ Implementada`).

**Reverte/altera**: fecha D-6/D-7 (feature implementada). Não reabre nenhuma decisão anterior.
