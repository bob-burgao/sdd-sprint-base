# Integração com o iam-service

> Contrato técnico exato a implementar no FrontBase, extraído das specs em `Branchs/iam-service/docs/features/*.md` (fonte de verdade — em caso de divergência futura, a spec do iam-service vence, não este documento). Cobre só o necessário para Login, Seleção de Empresa e Dashboard — o restante do IAM (usuários, permissões, módulos administrativos) fica fora de escopo desta base.

## Por que o modelo atual do FrontBase está errado

O código hoje assume um backend que **nunca existiu de fato**: login com `username`/`senha` devolvendo `tenant_id` e `is_global_admin` na mesma resposta, header `X-Tenant-Id` em toda requisição, e endpoints `GET /tenants`/`GET /tenants/me`. O iam-service real funciona de forma bem diferente — a troca de empresa é um passo explícito e separado do login, e não existe header de tenant: o contexto de empresa vive **dentro do JWT** (`tenant_id` nas claims).

## Envelope de erro (todas as respostas de erro)

```json
{
  "http_code": 400,
  "message": "mensagem legível",
  "internal_code": "AUTH_003"
}
```

`internal_code` é o identificador estável para lógica no cliente (ex: distinguir `AUTH_004` de outros 401); `message` é só para exibição.

## Claims do JWT (não decodificar no cliente — só para entender o que `permissions`/`is_global_admin` representam)

```go
type Claims struct {
    UserID        string   `json:"user_id"`
    Email         string   `json:"email"`
    Username      string   `json:"username"`
    TenantID      string   `json:"tenant_id"`       // = company_id; vazio até o context-switch
    IsGlobalAdmin bool     `json:"is_global_admin"`
    Permissions   []string `json:"permissions"`      // vazio até o context-switch
}
```

## Fluxo completo

```
1. POST /api/v1/auth/login          { email, password }
   → 200 { token, expireAt }                                    (token de IDENTIDADE, sem tenant_id/permissions, sem refreshToken)

2. [GAP] listar empresas do usuário para a tela de seleção — ver features/list-my-companies.md
   → usuário (ou Global Admin) escolhe uma empresa

3. POST /api/v1/auth/context-switch  Header Authorization: Bearer <token>
                                      { company_id }
   → 200 { token, refreshToken, expireAt }                       (token COMPLETO: tenant_id + permissions preenchidos)

4. [uso normal] Header Authorization: Bearer <token> em toda requisição — NUNCA enviar X-Tenant-Id, não existe no iam-service

5. POST /api/v1/auth/refresh         { refreshToken }             (endpoint público, sem Authorization header)
   → 200 { token, refreshToken, expireAt }                       (rotação: o refreshToken enviado deixa de valer)
```

Pontos que quebram qualquer suposição do código atual:

- **Login não devolve `refreshToken`.** Só existe `refreshToken` depois do primeiro `context-switch`. Se o usuário fechar a aba entre login e seleção de empresa, precisa logar de novo (não há refresh nesse meio-tempo) — aceitável, pois o access token de identidade tem TTL curto e o fluxo é rápido.
- **Não existe `X-Tenant-Id`.** O interceptor de request deve enviar só `Authorization: Bearer <token>`.
- **`is_global_admin` não vem do login.** Vem de `GET /users/me` (`is_global_admin` no corpo) ou, após context-switch, das claims do próprio token (mas o cliente não decodifica JWT — usar `GET /users/me`).
- **Refresh não usa `Authorization` header**, só o body `{ refreshToken }`.

## Endpoints por tela

### Login

`POST /api/v1/auth/login`

```json
// request
{ "email": "string", "password": "string" }
// 200
{ "token": "jwt", "expireAt": "2026-07-15T18:00:00Z" }
```

Erros: `400 AUTH_003` (campo faltando), `401 AUTH_004` (credenciais inválidas — mensagem genérica, cobre "não existe"/"deletado"/"senha errada"), `500 AUTH_005`/`AUTH_006`.

### Seleção de Empresa

Gap D-1 resolvido — o iam-service implementou `GET /api/v1/users/me/companies` (ver [features/list-my-companies.md](features/list-my-companies.md)). Contrato **revisado em 2026-07-16** por [features/my-companies-role-signal.md](features/my-companies-role-signal.md) (Variante A, decision-log D-28 do iam-service — ver [decision-log.md](decision-log.md) D-7 deste repo): o endpoint deixou de devolver `200 []` "sem consultar o banco" para Global Admin e passou a ser **um único endpoint paginado/filtrável para os dois papéis**, eliminando a estratégia de tentar `GET /companies/paginated` e cair para `GET /users/me/companies` em `403` que este documento descrevia antes (ainda documentada como histórico em [decision-log.md D-4](decision-log.md#d-4--gap-d-1-resolvido-getusersmecompanies-implementado-no-iam-service-2026-07-16)).

**`GET /api/v1/users/me/companies`** — só `JWTAuthMiddleware` (funciona com token de identidade, sem `tenant_id`). Serve os dois papéis:

- **Global Admin**: devolve o mesmo dataset paginado de `GET /companies/paginated` (todas as empresas ativas do SaaS, exceto soft-deletadas).
- **Usuário comum**: devolve as empresas onde existe vínculo ativo em `company_users` (`enabled = true`, `companies.deleted_at IS NULL`), incluindo empresas com `status = 'inactive'` (a UI decide o que fazer visualmente com elas).
- O servidor decide qual dataset consultar internamente (`claims.IsGlobalAdmin`) — o cliente não precisa mais descobrir o papel do usuário nem fazer uma segunda chamada.

**Request** — parâmetros de query, todos opcionais:

| Parâmetro | Tipo | Default | Máximo |
|---|---|---|---|
| `page` | int | `1` | — |
| `size` | int | `10` | `100` |
| `search` | string | — | filtra por `corporate_name` **ou** `trade_name`, case-insensitive, `contains` |

**Response 200** — envelope paginado (mesmo shape de `CompanyPaginatedResponse`, já usado pelo FrontBase para `GET /companies/paginated`):

```json
{
  "page": 1,
  "size": 10,
  "totalPages": 5,
  "totalItems": 42,
  "data": [
    { "id": "uuid", "corporate_name": "string", "trade_name": "string ou null", "status": "active" }
  ]
}
```

Erros: `500 COMPANY_019` (caminho Global Admin, herdado de `find-companies-paginated.md`), `500 COMPANY_065` (caminho usuário comum).

**`GET /api/v1/companies/paginated`** (`RequireGlobalAdmin()`) continua existindo sem mudanças de contrato (só ganhou o mesmo parâmetro `search`, aditivo) — não é mais usado pela tela de Seleção de Empresa, mas continua disponível para eventuais telas administrativas futuras que precisem restringir a listagem só a Global Admin.

Depois de escolhida a empresa:

`POST /api/v1/auth/context-switch`

```json
// request — Header Authorization: Bearer <token identidade ou de outra empresa>
{ "company_id": "uuid" }
// 200
{ "token": "jwt completo", "refreshToken": "opaco", "expireAt": "datetime" }
```

Erros: `400 AUTH_020` (`company_id` ausente), `404 AUTH_021` (empresa não existe/soft-deletada), `403 AUTH_022` (usuário comum sem vínculo ativo em `company_users`), `500 AUTH_023`/`AUTH_024`.

### Dashboard (Home pós-login)

- `GET /api/v1/users/me` → `{ id, name, email, created_at, is_global_admin }` (401 se token ausente/inválido; 404 `USER_008` se usuário sumiu).
- `GET /api/v1/companies/me` → `{ id, id_company_parent, corporate_name, trade_name, tax_id, status, created_at, updated_at }`. Erros: `400 COMPANY_040` (token sem `tenant_id` — usuário nunca fez context-switch), `404 COMPANY_041`.
- `GET /api/v1/companies/me/modules` → array (sem paginação) de `{ id, name, code, status, starts_at, expires_at }` — módulos ativos assinados pela empresa. Útil para popular dinamicamente a navegação lateral no futuro (`AppSidebar`), em vez dos itens hardcoded do app antigo. Erros: `400 MODULE_012`, `500 MODULE_013`.

### Refresh (transparente, interceptor)

`POST /api/v1/auth/refresh`

```json
// request — sem Authorization header
{ "refreshToken": "string" }
// 200
{ "token": "jwt", "refreshToken": "novo opaco", "expireAt": "datetime" }
```

Erro único para qualquer falha de validação: `401 AUTH_034` (token inexistente/expirado/consumido, usuário/empresa/vínculo inválido) — tratar todos como "sessão expirada, refazer login". `400 AUTH_033` (corpo vazio), `500 AUTH_035`/`AUTH_036`.

## `localStorage` — novo esquema de chaves

Substitui o esquema `passadocar_*` atual:

| Chave | Conteúdo | Observação |
|---|---|---|
| `authToken` | JWT atual (identidade ou completo) | |
| `authTokenExpireAt` | ISO datetime | do campo `expireAt` |
| `refreshToken` | opaco | só existe depois do primeiro `context-switch` |
| `selectedCompanyId` | uuid | espelha o `tenant_id` do token atual, usado só para UI (ex: destacar empresa ativa no seletor) |
| `user` | `{ id, name, email, is_global_admin }` | cache de `GET /users/me`, não fonte de verdade — sempre refetchable |

Não gravar mais `is_global_admin` "solto" no nível do login — só depois de `GET /users/me` ou de um `context-switch`.

## Checklist de divergências a corrigir no código (resumo do que muda tecnicamente)

1. `src/lib/storage.ts` — renomear chaves, remover `tenant_id`/`is_global_admin` do momento do login.
2. `src/api/client.ts` — remover header `X-Tenant-Id`; interceptor de 401 chama `POST /auth/refresh` com `{ refreshToken }` (não `{ refresh_token }`) e trata resposta `{ token, refreshToken, expireAt }` (não `access_token`/`refresh_token`).
3. `src/api/auth.ts` — `login(email, password)`, `contextSwitch(companyId)`, `refresh(refreshToken)`; remover `me()` daqui (vira `usersApi.me()`).
4. `src/hooks/api/useAuth.ts` — login não busca mais `tenant`/`me` automaticamente (não tem `tenant_id` ainda); fluxo passa a ser login → navegar para seleção de empresa → `contextSwitch` → navegar para dashboard.
5. Tipos em `src/types/auth.ts` — `LoginRequest { email, password }` (não `username`), `LoginResponse { token, expireAt }` (não `access_token`/`refresh_token`/`tenant_id`/`is_global_admin`).
