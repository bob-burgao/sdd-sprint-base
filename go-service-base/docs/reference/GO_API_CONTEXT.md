# Contexto de IA — Padrão de Desenvolvimento de APIs em Go

> Este documento é o guia completo e autossuficiente para criação de APIs RESTful em Go. Uma IA seguindo este documento deve ser capaz de gerar um projeto funcional, compilável e testável do zero, alterando apenas os nomes específicos do projeto.

---

## Como usar este documento

**Ao criar um novo projeto**, substitua globalmente:

| Placeholder | Substituir por |
|---|---|
| `my-service` | Nome do serviço em kebab-case (ex: `user-service`) |
| `github.com/org` | Caminho real da organização no Go module |
| `MyEntity` / `myentity` | Nome da entidade em PascalCase / camelCase |
| `my_entity` | Nome da entidade em snake_case (usado em permissões e erros) |
| `my-entities` | Nome da rota REST no plural (ex: `users`) |
| `ME_` | Prefixo dos códigos de erro do módulo (ex: `USER_`) |

---

## Diretrizes de Trabalho

- **Em caso de dúvida, perguntar antes de implementar.**
- **Exibir a solução proposta antes de aplicar qualquer ajuste**, aguardando aprovação.
- **Documentar tudo que foi feito**, para que sirva de base de entendimento futuro.
- **Não executar nenhum comando git** sem permissão explícita.
- **Criar testes unitários** cobrindo no mínimo **90% do código**.
- **Toda API deve ter artefatos Bruno** na pasta `bruno/`, seguindo os conceitos do Bruno.
- **Não adicionar features, abstrações ou refatorações além do escopo solicitado.**
- **Não adicionar comentários óbvios** — apenas quando o "por quê" não for evidente no código.

---

## Especificações Técnicas

| Item | Biblioteca / Versão |
|---|---|
| Linguagem | Go 1.24+ |
| Framework HTTP | `github.com/gofiber/fiber/v2` v2.52.5 |
| Banco NoSQL | `go.mongodb.org/mongo-driver` v1.15.0 |
| Banco SQL | `github.com/lib/pq` v1.10.9 (quando aplicável) |
| Cache | `github.com/redis/go-redis/v9` v9.5.1 |
| JWT | `github.com/golang-jwt/jwt/v5` v5.2.1 |
| Config | `github.com/caarlos0/env/v6` v6.10.1 + `github.com/joho/godotenv` v1.5.1 |
| Logger | `github.com/rs/zerolog` v1.33.0 |
| UUID | `github.com/google/uuid` v1.6.0 |
| Containerização | Docker + Docker Compose |

---

## Estrutura de Pastas

```
my-service/
├── app/                              # Módulos de regra de negócio
│   └── myentity/
│       ├── entity.go                 # Structs de domínio, DTOs, tipos locais
│       ├── repository.go             # Acesso ao banco (interface + implementação)
│       ├── service.go                # Regras de negócio
│       ├── handler.go                # Handlers HTTP
│       ├── routes.go                 # Wiring: repo → service → handler → rotas
│       └── service_test.go           # Testes unitários da service
├── cfg/
│   ├── cfg.go                        # Singleton de carregamento de envs
│   ├── config_env.go                 # Struct Environment com todas as variáveis
│   └── constants.go                  # Permissões, roles, nomes de ambiente
├── cmd/
│   └── api/
│       └── api.go                    # Entrypoint
├── common/
│   ├── error_helper.go               # Struct ErrorException + helpers
│   ├── err_exceptions.go             # Instâncias predefinidas de erros
│   └── pageable.go                   # Structs genéricas de paginação
├── docs/                             # Documentos técnicos do projeto
├── internal/
│   ├── database/
│   │   └── mongo/
│   │       └── connection.go         # Singleton de conexão MongoDB
│   ├── cache/
│   │   └── redis/
│   │       └── connection.go         # Singleton de conexão Redis
│   ├── runtime/
│   │   ├── runtime.go                # Inicialização (logger, config)
│   │   └── graceful_shutdown.go      # Graceful shutdown
│   └── server/
│       ├── server.go                 # Setup do Fiber
│       ├── router.go                 # Registro de rotas
│       └── middleware/
│           └── auth.go               # JWT, permissões, tenant
├── bruno/                            # Coleções Bruno
│   ├── bruno.json
│   ├── environments/
│   │   └── local.bru
│   └── myentity/
│       └── *.bru
├── .env.example
├── .gitignore
├── Dockerfile
├── docker-compose.yml
├── go.mod
├── go.sum
├── makefile
└── README.md
```

---

## `go.mod`

```
module github.com/org/my-service

go 1.24

require (
    github.com/caarlos0/env/v6 v6.10.1
    github.com/gofiber/fiber/v2 v2.52.5
    github.com/golang-jwt/jwt/v5 v5.2.1
    github.com/google/uuid v1.6.0
    github.com/joho/godotenv v1.5.1
    github.com/redis/go-redis/v9 v9.5.1
    github.com/rs/zerolog v1.33.0
    go.mongodb.org/mongo-driver v1.15.0
)
```

> Após criar o `go.mod` com `go mod init github.com/org/my-service`, adicionar as dependências com `go mod tidy` após escrever o código.

---

## Camada de Infraestrutura (`internal/`)

### `cmd/api/api.go`

```go
package main

import (
    "fmt"

    "github.com/org/my-service/cfg"
    "github.com/org/my-service/internal/runtime"
    "github.com/org/my-service/internal/server"
)

func main() {
    config := cfg.Env()
    rt := runtime.New()
    serv := server.New(rt)

    done := make(chan bool, 1)

    go func() {
        if err := serv.Listen(fmt.Sprintf(":%s", config.ServerPort)); err != nil {
            panic(fmt.Sprintf("http server error: %s", err))
        }
    }()

    go runtime.GracefulShutdown(serv.ShutdownWithContext, done)

    <-done
    rt.Logger.Info().Msg("Graceful shutdown complete.")
}
```

---

### `internal/runtime/runtime.go`

```go
package runtime

import (
    "github.com/org/my-service/cfg"
    "github.com/rs/zerolog"
    "github.com/rs/zerolog/log"
)

type Runtime struct {
    Logger zerolog.Logger
    Envs   *cfg.Environment
}

func New() *Runtime {
    zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
    zerolog.SetGlobalLevel(zerolog.InfoLevel)

    logger := log.With().Str("service", cfg.Env().ServiceName).Logger()

    return &Runtime{
        Logger: logger,
        Envs:   cfg.Env(),
    }
}
```

---

### `internal/runtime/graceful_shutdown.go`

```go
package runtime

import (
    "context"
    "log"
    "os/signal"
    "syscall"
    "time"
)

type ShutdownFunc = func(ctx context.Context) error

func GracefulShutdown(shutdownFunc ShutdownFunc, done chan bool) {
    ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
    defer stop()

    <-ctx.Done()

    log.Println("shutting down gracefully, press Ctrl+C again to force")

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    if err := shutdownFunc(ctx); err != nil {
        log.Printf("Server forced to shutdown with error: %v", err)
    }

    log.Println("Server exiting")
    done <- true
}
```

---

### `internal/server/server.go`

```go
package server

import (
    "time"

    "github.com/org/my-service/cfg"
    "github.com/org/my-service/internal/runtime"
    "github.com/gofiber/fiber/v2"
    "github.com/gofiber/fiber/v2/middleware/cors"
    "github.com/gofiber/fiber/v2/middleware/logger"
)

type FiberServer struct {
    *fiber.App
}

func New(rt *runtime.Runtime) *FiberServer {
    config := cfg.Env()

    server := &FiberServer{
        App: fiber.New(fiber.Config{
            ServerHeader: config.ServiceName,
            AppName:      config.ServiceName,
        }),
    }

    server.Use(cors.New(cors.Config{
        AllowOrigins:     "*",
        AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS,PATCH",
        AllowHeaders:     "Accept,Authorization,Content-Type,X-Tenant-ID",
        AllowCredentials: false,
        MaxAge:           300,
    }))

    server.Use(logger.New(logger.Config{
        TimeFormat: time.RFC3339Nano,
        Format:     "[${ip}]:${port} ${status} - ${method} ${path}\n",
    }))

    server.registerRoutes(rt)

    return server
}
```

---

### `internal/server/router.go`

```go
package server

import (
    "github.com/org/my-service/cfg"
    "github.com/org/my-service/internal/runtime"

    // Importar módulos aqui:
    // "github.com/org/my-service/app/myentity"

    "github.com/gofiber/fiber/v2"
)

func (s *FiberServer) registerRoutes(rt *runtime.Runtime) {
    config := cfg.Env()

    s.App.Get("/health", func(c *fiber.Ctx) error {
        return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "ok"})
    })

    s.App.Get("/up", func(c *fiber.Ctx) error {
        return c.SendString("OK")
    })

    // Registrar rotas dos módulos:
    _ = config
    // myentity.RegisterRoutes(s.App, config)
}
```

---

### `internal/server/middleware/auth.go`

```go
package middleware

import (
    "strings"

    "github.com/org/my-service/cfg"
    "github.com/org/my-service/common"
    "github.com/gofiber/fiber/v2"
    "github.com/golang-jwt/jwt/v5"
)

type Claims struct {
    UserID        string   `json:"user_id"`
    Email         string   `json:"email"`
    Username      string   `json:"username"`
    TenantID      string   `json:"tenant_id"`
    IsGlobalAdmin bool     `json:"is_global_admin"`
    Permissions   []string `json:"permissions"`
    jwt.RegisteredClaims
}

const (
    authorizationHeader = "Authorization"
    bearerPrefix        = "Bearer "
)

// JWTAuthMiddleware valida o token JWT e popula c.Locals com as claims.
func JWTAuthMiddleware(config *cfg.Environment) fiber.Handler {
    return func(c *fiber.Ctx) error {
        authHeader := c.Get(authorizationHeader)
        if authHeader == "" || !strings.HasPrefix(authHeader, bearerPrefix) {
            return c.Status(common.ErrorUnauthorized.HTTPCode).JSON(common.ErrorUnauthorized)
        }

        tokenString := strings.TrimPrefix(authHeader, bearerPrefix)

        token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
            if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
                return nil, fiber.NewError(fiber.StatusUnauthorized, "invalid signing method")
            }
            return []byte(config.JWTSecretKey), nil
        })

        if err != nil || !token.Valid {
            return c.Status(common.ErrorUnauthorized.HTTPCode).JSON(common.ErrorUnauthorized)
        }

        claims, ok := token.Claims.(*Claims)
        if !ok {
            return c.Status(common.ErrorUnauthorized.HTTPCode).JSON(common.ErrorUnauthorized)
        }

        c.Locals("user_id", claims.UserID)
        c.Locals("email", claims.Email)
        c.Locals("username", claims.Username)
        c.Locals("tenant_id", claims.TenantID)
        c.Locals("is_global_admin", claims.IsGlobalAdmin)
        c.Locals("permissions", claims.Permissions)

        return c.Next()
    }
}

// TenantContextMiddleware resolve o tenant_id com prioridade: Header > Query > Token.
// Global Admin pode sobrescrever o tenant via Header X-Tenant-ID ou query ?tenant_id=.
func TenantContextMiddleware() fiber.Handler {
    return func(c *fiber.Ctx) error {
        tenantIDFromToken, _ := c.Locals("tenant_id").(string)
        isGlobalAdmin, _ := c.Locals("is_global_admin").(bool)

        tenantID := tenantIDFromToken

        if isGlobalAdmin {
            if h := c.Get("X-Tenant-ID"); h != "" {
                tenantID = h
            } else if q := c.Query("tenant_id"); q != "" {
                tenantID = q
            }
        }

        c.Locals("tenant_id", tenantID)
        return c.Next()
    }
}

// RequireTenantID rejeita a requisição com 400 se o tenant_id estiver ausente.
// Deve ser usado APÓS TenantContextMiddleware.
func RequireTenantID() fiber.Handler {
    return func(c *fiber.Ctx) error {
        tenantID, ok := c.Locals("tenant_id").(string)
        if !ok || tenantID == "" {
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
                "http_code":     fiber.StatusBadRequest,
                "message":       "tenant_id is required for this operation",
                "internal_code": "TENANT_REQUIRED",
            })
        }
        return c.Next()
    }
}

// RequireAnyPermission permite acesso se o usuário tiver ao menos uma das permissões listadas.
// global:admin tem acesso a tudo automaticamente.
func RequireAnyPermission(requiredPermissions ...string) fiber.Handler {
    return func(c *fiber.Ctx) error {
        permissions, ok := c.Locals("permissions").([]string)
        if !ok {
            return c.Status(common.ErrorForbidden.HTTPCode).JSON(common.ErrorForbidden)
        }

        for _, p := range permissions {
            if p == cfg.PERMISSION_GLOBAL_ADMIN {
                return c.Next()
            }
        }

        for _, userPerm := range permissions {
            for _, reqPerm := range requiredPermissions {
                if userPerm == reqPerm {
                    return c.Next()
                }
            }
        }

        return c.Status(common.ErrorForbidden.HTTPCode).JSON(common.ErrorForbidden)
    }
}

// GetLoggedUser retorna as claims do usuário autenticado a partir do contexto.
// Deve ser chamado apenas após JWTAuthMiddleware.
func GetLoggedUser(c *fiber.Ctx) Claims {
    return Claims{
        UserID:        c.Locals("user_id").(string),
        Email:         c.Locals("email").(string),
        Username:      c.Locals("username").(string),
        TenantID:      c.Locals("tenant_id").(string),
        IsGlobalAdmin: c.Locals("is_global_admin").(bool),
        Permissions:   c.Locals("permissions").([]string),
    }
}

// GetTenantID retorna o tenant_id do contexto da requisição.
func GetTenantID(c *fiber.Ctx) string {
    tenantID, _ := c.Locals("tenant_id").(string)
    return tenantID
}

// GetUserID retorna o user_id do contexto da requisição.
func GetUserID(c *fiber.Ctx) string {
    userID, _ := c.Locals("user_id").(string)
    return userID
}

// IsGlobalAdmin verifica se o usuário autenticado é Global Admin.
func IsGlobalAdmin(c *fiber.Ctx) bool {
    isAdmin, _ := c.Locals("is_global_admin").(bool)
    return isAdmin
}

// RequireGlobalAdmin rejeita com 403 se o usuário não for Global Admin.
func RequireGlobalAdmin() fiber.Handler {
    return func(c *fiber.Ctx) error {
        if !IsGlobalAdmin(c) {
            return c.Status(common.ErrorForbidden.HTTPCode).JSON(common.ErrorForbidden)
        }
        return c.Next()
    }
}

const internalServiceKeyHeader = "X-Internal-Api-Key"

// RequireInternalServiceKey protege rotas chamadas por OUTRO SERVIÇO (nunca
// por um usuário final) — comparação simples do header X-Internal-Api-Key
// contra config.InternalServiceAPIKey, um segredo único compartilhado por
// toda a plataforma (não é JWT de usuário, não passa por
// JWTAuthMiddleware/RequireAnyPermission). Mesmo padrão já em produção no
// endpoint interno de auditoria (audit-service, POST /api/v1/audit-logs);
// aqui é só a versão formalizada no scaffold, para qualquer serviço reaproveitar.
//
// Uso pretendido: só chamadas de LEITURA/validação entre serviços (ex.: um
// serviço confirma que um ID referenciado existe em outro, antes de gravar
// uma referência fraca). Nunca usar para expor escrita cross-serviço — rota
// de escrita continua exigindo JWT de usuário real (JWTAuthMiddleware) ou
// permanece 100% interna ao próprio serviço.
func RequireInternalServiceKey(config *cfg.Environment) fiber.Handler {
    return func(c *fiber.Ctx) error {
        key := c.Get(internalServiceKeyHeader)
        if key == "" || config.InternalServiceAPIKey == "" || key != config.InternalServiceAPIKey {
            return c.Status(common.ErrorUnauthorized.HTTPCode).JSON(common.ErrorUnauthorized)
        }
        return c.Next()
    }
}
```

---

### `internal/database/mongo/connection.go`

```go
package mongo

import (
    "context"
    "sync"
    "time"

    "go.mongodb.org/mongo-driver/mongo"
    "go.mongodb.org/mongo-driver/mongo/options"
)

var (
    dbInstance *mongo.Database
    once       sync.Once
)

// GetDatabase retorna o singleton do banco de dados MongoDB.
// Faz panic se não conseguir conectar — erro fatal no startup.
func GetDatabase(uri, dbName string) *mongo.Database {
    once.Do(func() {
        ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
        defer cancel()

        client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
        if err != nil {
            panic("failed to connect to MongoDB: " + err.Error())
        }

        if err = client.Ping(ctx, nil); err != nil {
            panic("failed to ping MongoDB: " + err.Error())
        }

        dbInstance = client.Database(dbName)
    })

    return dbInstance
}
```

---

### `internal/cache/redis/connection.go`

```go
package redis

import (
    "sync"

    "github.com/redis/go-redis/v9"
)

var (
    clientInstance *redis.Client
    once           sync.Once
)

// GetClient retorna o singleton do cliente Redis.
func GetClient(addr, password string, db int) *redis.Client {
    once.Do(func() {
        clientInstance = redis.NewClient(&redis.Options{
            Addr:     addr,
            Password: password,
            DB:       db,
        })
    })

    return clientInstance
}
```

**Padrão de uso do Redis em uma service (cache-aside):**

```go
// No routes.go do módulo:
redisClient := redis.GetClient(config.RedisAddr, config.RedisPassword, config.RedisDB)

// Na service, injetar o cliente Redis como dependência opcional:
type service struct {
    repo  Repository
    cache *goredis.Client  // goredis "github.com/redis/go-redis/v9"
}

// Exemplo de cache-aside no GetByID:
func (s *service) GetMyEntityByID(id string) (*MyEntityResponse, error) {
    ctx := context.Background()
    cacheKey := "my_entity:" + id

    // Tenta ler do cache
    cached, err := s.cache.Get(ctx, cacheKey).Result()
    if err == nil {
        var resp MyEntityResponse
        if json.Unmarshal([]byte(cached), &resp) == nil {
            return &resp, nil
        }
    }

    // Cache miss: busca no banco
    entity, err := s.repo.FindByID(id)
    if err != nil {
        return nil, common.ErrMyEntityNotFound
    }

    resp := entity.ToResponse()

    // Salva no cache por 5 minutos
    if data, err := json.Marshal(resp); err == nil {
        s.cache.Set(ctx, cacheKey, data, 5*time.Minute)
    }

    return &resp, nil
}
```

---

## Camada Comum (`common/`)

### `common/pageable.go`

```go
package common

type (
    PageableRequest[T any] struct {
        Page    int32 `json:"page"`
        Size    int32 `json:"size"`
        Filters *T    `json:"filters,omitempty"`
    }

    PageableResponse[T any] struct {
        Page       int32 `json:"page"`
        Size       int32 `json:"size"`
        TotalPages int32 `json:"totalPages"`
        TotalItems int64 `json:"totalItems"`
        Data       []T   `json:"data"`
    }
)
```

---

### `common/error_helper.go`

```go
package common

import (
    "errors"
    "fmt"
    "net/http"

    "github.com/gofiber/fiber/v2"
)

// ErrorException representa um erro padronizado da API.
type ErrorException struct {
    HTTPCode     int    `json:"http_code"`
    Message      string `json:"message"`
    InternalCode string `json:"internal_code"`
}

func (e *ErrorException) Error() string {
    return fmt.Sprintf("[%s] %s", e.InternalCode, e.Message)
}

// NewErrorException cria uma instância de ErrorException.
func NewErrorException(httpCode int, message, internalCode string) *ErrorException {
    return &ErrorException{
        HTTPCode:     httpCode,
        Message:      message,
        InternalCode: internalCode,
    }
}

func BadRequest(message, internalCode string) *ErrorException {
    return &ErrorException{HTTPCode: http.StatusBadRequest, Message: message, InternalCode: internalCode}
}

func Unauthorized(message, internalCode string) *ErrorException {
    return &ErrorException{HTTPCode: http.StatusUnauthorized, Message: message, InternalCode: internalCode}
}

func Forbidden(message, internalCode string) *ErrorException {
    return &ErrorException{HTTPCode: http.StatusForbidden, Message: message, InternalCode: internalCode}
}

func NotFound(message, internalCode string) *ErrorException {
    return &ErrorException{HTTPCode: http.StatusNotFound, Message: message, InternalCode: internalCode}
}

func Conflict(message, internalCode string) *ErrorException {
    return &ErrorException{HTTPCode: http.StatusConflict, Message: message, InternalCode: internalCode}
}

func InternalServerError(message, internalCode string) *ErrorException {
    return &ErrorException{HTTPCode: http.StatusInternalServerError, Message: message, InternalCode: internalCode}
}

// HttpRespondWithError responde com o ErrorException tipado ou com erro genérico 500.
func HttpRespondWithError(ctx *fiber.Ctx, err error) error {
    var errEx *ErrorException
    if errors.As(err, &errEx) {
        return ctx.Status(errEx.HTTPCode).JSON(errEx)
    }
    return ctx.Status(fiber.StatusInternalServerError).JSON(&ErrorException{
        HTTPCode:     http.StatusInternalServerError,
        Message:      "Internal server error",
        InternalCode: "INT_001",
    })
}
```

---

### `common/err_exceptions.go`

Contém os erros base do sistema. **Cada módulo adiciona seu próprio bloco `var (...)` neste arquivo.**

```go
package common

import "net/http"

// Erros internos e de infraestrutura
var (
    ErrInternalServer = &ErrorException{
        HTTPCode: http.StatusInternalServerError, Message: "Internal server error", InternalCode: "INT_001",
    }
    ErrDatabaseOperation = &ErrorException{
        HTTPCode: http.StatusInternalServerError, Message: "Database operation failed", InternalCode: "INT_002",
    }
    ErrUnmarshalData = &ErrorException{
        HTTPCode: http.StatusInternalServerError, Message: "Failed to unmarshal data", InternalCode: "INT_003",
    }
    ErrNotFound = &ErrorException{
        HTTPCode: http.StatusNotFound, Message: "Resource not found", InternalCode: "GEN_001",
    }
)

// Erros de autenticação e autorização
var (
    ErrorUnauthorized = &ErrorException{
        HTTPCode: http.StatusUnauthorized, Message: "Unauthorized", InternalCode: "AUTH_001",
    }
    ErrorForbidden = &ErrorException{
        HTTPCode: http.StatusForbidden, Message: "Forbidden", InternalCode: "AUTH_002",
    }
)

// -----------------------------------------------------------------
// Erros do módulo MyEntity — prefixo ME_
// -----------------------------------------------------------------
var (
    ErrMyEntityCreateFailed = &ErrorException{
        HTTPCode: http.StatusInternalServerError, Message: "Failed to create entity", InternalCode: "ME_001",
    }
    ErrMyEntityNotFound = &ErrorException{
        HTTPCode: http.StatusNotFound, Message: "Entity not found", InternalCode: "ME_002",
    }
    ErrMyEntityUpdateFailed = &ErrorException{
        HTTPCode: http.StatusInternalServerError, Message: "Failed to update entity", InternalCode: "ME_003",
    }
    ErrMyEntityListFailed = &ErrorException{
        HTTPCode: http.StatusInternalServerError, Message: "Failed to list entities", InternalCode: "ME_004",
    }
    ErrMyEntityDeleteFailed = &ErrorException{
        HTTPCode: http.StatusInternalServerError, Message: "Failed to delete entity", InternalCode: "ME_005",
    }
    ErrMyEntityInvalidRequestBody = &ErrorException{
        HTTPCode: http.StatusBadRequest, Message: "Invalid request body", InternalCode: "ME_006",
    }
    ErrMyEntityIDRequired = &ErrorException{
        HTTPCode: http.StatusBadRequest, Message: "Entity ID is required", InternalCode: "ME_007",
    }
    ErrMyEntityAlreadyExists = &ErrorException{
        HTTPCode: http.StatusConflict, Message: "Entity already exists", InternalCode: "ME_008",
    }
)
```

**Convenção de prefixos de códigos de erro:**

| Prefixo | Módulo |
|---|---|
| `INT_` | Erros internos de infraestrutura |
| `GEN_` | Erros genéricos de domínio |
| `AUTH_` | Autenticação e autorização |
| `TENANT_` | Tenant |
| `CLIENT_` | Clientes |
| `USER_` | Usuários |
| `<SIGLA>_` | Cada novo módulo define seu prefixo |

---

## Camada de Configuração (`cfg/`)

### `cfg/cfg.go`

```go
package cfg

import (
    "log"

    "github.com/caarlos0/env/v6"
    "github.com/joho/godotenv"
)

var environment *Environment

// Env retorna o singleton de configuração.
// Carrega .env automaticamente se existir.
func Env() *Environment {
    if environment == nil {
        _ = godotenv.Load()
        environment = new(Environment)
        if err := env.Parse(environment); err != nil {
            log.Printf("Error loading environment variables: %v\n", err)
        }
    }
    return environment
}
```

---

### `cfg/config_env.go`

```go
package cfg

type Environment struct {
    // Server
    ServerPort  string `env:"SERVER_PORT"  envDefault:"8080"`
    ServerHost  string `env:"SERVER_HOST"  envDefault:"0.0.0.0"`
    ServiceName string `env:"SERVICE_NAME" envDefault:"my-service"`
    Environment string `env:"ENVIRONMENT"  envDefault:"development"`
    LogLevel    string `env:"LOG_LEVEL"    envDefault:"info"`

    // MongoDB
    MongoURI      string `env:"MONGO_URI"      envDefault:"mongodb://localhost:27017"`
    MongoDatabase string `env:"MONGO_DATABASE" envDefault:"my_service_db"`

    // PostgreSQL (quando aplicável)
    PostgresDSN string `env:"POSTGRES_DSN" envDefault:""`

    // Redis
    RedisAddr     string `env:"REDIS_ADDR"     envDefault:"localhost:6379"`
    RedisPassword string `env:"REDIS_PASSWORD" envDefault:""`
    RedisDB       int    `env:"REDIS_DB"       envDefault:"0"`

    // Auth
    JWTSecretKey         string `env:"JWT_SECRET_KEY"          envDefault:"supersecretkey"`
    JWTAccessTokenExpiry int    `env:"JWT_ACCESS_TOKEN_EXPIRY" envDefault:"15"`

    // Chamada serviço-a-serviço (leitura/validação interna, nunca para escrita
    // cross-serviço) — ver RequireInternalServiceKey em middleware/auth.go.
    // Segredo único, compartilhado por toda a plataforma (mesmo valor em todo
    // serviço que chama ou é chamado por outro serviço internamente) — não é
    // um segredo por par de serviços. Substitui o antigo campo `ClientSecrets`
    // (nunca chegou a ser implementado em nenhum serviço; ver decision-log
    // deste scaffold).
    InternalServiceAPIKey string `env:"INTERNAL_SERVICE_API_KEY" envDefault:""`
}
```

---

### `cfg/constants.go`

```go
package cfg

// Ambientes
const (
    ENV_DEVELOPMENT = "development"
    ENV_STAGING     = "staging"
    ENV_PRODUCTION  = "production"
)

// Permissão global — bypassa qualquer RequireAnyPermission
const (
    PERMISSION_GLOBAL_ADMIN = "global:admin"
)

// Permissões do módulo MyEntity
// Padrão: <modulo>:<acao>
const (
    PERMISSION_MY_ENTITY_CREATE = "my_entity:create"
    PERMISSION_MY_ENTITY_READ   = "my_entity:read"
    PERMISSION_MY_ENTITY_UPDATE = "my_entity:update"
    PERMISSION_MY_ENTITY_DELETE = "my_entity:delete"
    PERMISSION_MY_ENTITY_LIST   = "my_entity:list"
    PERMISSION_MY_ENTITY_ADMIN  = "my_entity:admin"
)
```

---

## Padrão de Módulo (`app/<modulo>/`)

Todo módulo tem exatamente **5 arquivos**. A ordem de leitura é: `entity.go` → `repository.go` → `service.go` → `handler.go` → `routes.go`.

---

### `app/myentity/entity.go`

```go
package myentity

import (
    "github.com/org/my-service/common"
    "time"
)

type StatusType string

const (
    StatusActive   StatusType = "ACTIVE"
    StatusInactive StatusType = "INACTIVE"
)

// MyEntity é a entidade persistida no banco.
type MyEntity struct {
    ID        string     `json:"_id"                   bson:"_id"`
    TenantID  string     `json:"tenant_id"             bson:"tenant_id"`
    Active    bool       `json:"active"                bson:"active"`
    Name      string     `json:"name"                  bson:"name"`
    Status    StatusType `json:"status"                bson:"status"`
    CreatedAt time.Time  `json:"created_at"            bson:"created_at"`
    CreatedBy string     `json:"created_by"            bson:"created_by"`
    UpdatedAt *time.Time `json:"updated_at,omitempty"  bson:"updated_at,omitempty"`
    UpdatedBy string     `json:"updated_by,omitempty"  bson:"updated_by,omitempty"`
}

type CreateMyEntityRequest struct {
    Name   string     `json:"name"   validate:"required,min=3,max=200"`
    Status StatusType `json:"status" validate:"required,oneof=ACTIVE INACTIVE"`
}

type UpdateMyEntityRequest struct {
    Name   *string     `json:"name,omitempty"`
    Status *StatusType `json:"status,omitempty"`
    Active *bool       `json:"active,omitempty"`
}

type MyEntityFilters struct {
    Name   *string     `json:"name,omitempty"`
    Status *StatusType `json:"status,omitempty"`
    Active *bool       `json:"active,omitempty"`
}

type MyEntityResponse struct {
    ID        string     `json:"id"`
    TenantID  string     `json:"tenant_id"`
    Active    bool       `json:"active"`
    Name      string     `json:"name"`
    Status    StatusType `json:"status"`
    CreatedAt time.Time  `json:"created_at"`
    CreatedBy string     `json:"created_by,omitempty"`
    UpdatedAt *time.Time `json:"updated_at,omitempty"`
    UpdatedBy string     `json:"updated_by,omitempty"`
}

func (e *MyEntity) ToResponse() MyEntityResponse {
    return MyEntityResponse{
        ID:        e.ID,
        TenantID:  e.TenantID,
        Active:    e.Active,
        Name:      e.Name,
        Status:    e.Status,
        CreatedAt: e.CreatedAt,
        CreatedBy: e.CreatedBy,
        UpdatedAt: e.UpdatedAt,
        UpdatedBy: e.UpdatedBy,
    }
}

type PageableMyEntityRequest  = common.PageableRequest[MyEntityFilters]
type PageableMyEntityResponse = common.PageableResponse[MyEntityResponse]
```

---

### `app/myentity/repository.go`

```go
package myentity

import (
    "context"
    "time"

    "github.com/org/my-service/common"
    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/mongo"
)

const collectionName = "my_entities"

type Repository interface {
    Create(entity *MyEntity) error
    Update(id string, entity *MyEntity) error
    FindByID(id, tenantID string) (*MyEntity, error)
    FindAll(tenantID string, filters *MyEntityFilters) ([]MyEntity, error)
    Delete(id, tenantID string) error
    Health() bool
}

type repository struct {
    db *mongo.Database
}

func NewRepository(db *mongo.Database) Repository {
    return &repository{db: db}
}

func (r *repository) collection() *mongo.Collection {
    return r.db.Collection(collectionName)
}

func (r *repository) Create(entity *MyEntity) error {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    if _, err := r.collection().InsertOne(ctx, entity); err != nil {
        return common.ErrMyEntityCreateFailed
    }
    return nil
}

func (r *repository) Update(id string, entity *MyEntity) error {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    filter := bson.M{"_id": id, "tenant_id": entity.TenantID}
    if _, err := r.collection().ReplaceOne(ctx, filter, entity); err != nil {
        return common.ErrMyEntityUpdateFailed
    }
    return nil
}

func (r *repository) FindByID(id, tenantID string) (*MyEntity, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    var entity MyEntity
    filter := bson.M{"_id": id, "tenant_id": tenantID}
    err := r.collection().FindOne(ctx, filter).Decode(&entity)
    if err != nil {
        return nil, common.ErrMyEntityNotFound
    }
    return &entity, nil
}

func (r *repository) FindAll(tenantID string, filters *MyEntityFilters) ([]MyEntity, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    filter := bson.M{"tenant_id": tenantID}

    if filters != nil {
        if filters.Active != nil {
            filter["active"] = *filters.Active
        }
        if filters.Name != nil {
            filter["name"] = bson.M{"$regex": *filters.Name, "$options": "i"}
        }
        if filters.Status != nil {
            filter["status"] = *filters.Status
        }
    }

    cursor, err := r.collection().Find(ctx, filter)
    if err != nil {
        return nil, common.ErrDatabaseOperation
    }
    defer cursor.Close(ctx)

    var entities []MyEntity
    if err = cursor.All(ctx, &entities); err != nil {
        return nil, common.ErrUnmarshalData
    }
    return entities, nil
}

func (r *repository) Delete(id, tenantID string) error {
    entity, err := r.FindByID(id, tenantID)
    if err != nil {
        return err
    }
    entity.Active = false
    return r.Update(id, entity)
}

func (r *repository) Health() bool {
    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
    defer cancel()
    return r.db.Client().Ping(ctx, nil) == nil
}
```

---

### `app/myentity/service.go`

```go
package myentity

import (
    "time"

    "github.com/org/my-service/common"
    "github.com/google/uuid"
)

type Service interface {
    CreateMyEntity(req *CreateMyEntityRequest, tenantID, userID string) (*MyEntityResponse, error)
    UpdateMyEntity(id string, req *UpdateMyEntityRequest, tenantID, userID string) (*MyEntityResponse, error)
    GetMyEntityByID(id, tenantID string) (*MyEntityResponse, error)
    ListMyEntities(tenantID string, filters *MyEntityFilters) ([]MyEntityResponse, error)
    ListMyEntitiesPaginated(tenantID string, req *PageableMyEntityRequest) (*PageableMyEntityResponse, error)
    DeleteMyEntity(id, tenantID, userID string) error
    HealthCheck() bool
}

type service struct {
    repo Repository
}

func NewService(repo Repository) Service {
    return &service{repo: repo}
}

func (s *service) CreateMyEntity(req *CreateMyEntityRequest, tenantID, userID string) (*MyEntityResponse, error) {
    entity := &MyEntity{
        ID:        "me_" + uuid.New().String(),
        TenantID:  tenantID,
        Active:    true,
        Name:      req.Name,
        Status:    req.Status,
        CreatedAt: time.Now(),
        CreatedBy: userID,
    }

    if err := s.repo.Create(entity); err != nil {
        return nil, common.ErrMyEntityCreateFailed
    }

    resp := entity.ToResponse()
    return &resp, nil
}

func (s *service) UpdateMyEntity(id string, req *UpdateMyEntityRequest, tenantID, userID string) (*MyEntityResponse, error) {
    entity, err := s.repo.FindByID(id, tenantID)
    if err != nil {
        return nil, common.ErrMyEntityNotFound
    }

    if req.Name != nil {
        entity.Name = *req.Name
    }
    if req.Status != nil {
        entity.Status = *req.Status
    }
    if req.Active != nil {
        entity.Active = *req.Active
    }

    now := time.Now()
    entity.UpdatedAt = &now
    entity.UpdatedBy = userID

    if err := s.repo.Update(id, entity); err != nil {
        return nil, common.ErrMyEntityUpdateFailed
    }

    resp := entity.ToResponse()
    return &resp, nil
}

func (s *service) GetMyEntityByID(id, tenantID string) (*MyEntityResponse, error) {
    entity, err := s.repo.FindByID(id, tenantID)
    if err != nil {
        return nil, common.ErrMyEntityNotFound
    }
    resp := entity.ToResponse()
    return &resp, nil
}

func (s *service) ListMyEntities(tenantID string, filters *MyEntityFilters) ([]MyEntityResponse, error) {
    entities, err := s.repo.FindAll(tenantID, filters)
    if err != nil {
        return nil, common.ErrMyEntityListFailed
    }

    responses := make([]MyEntityResponse, len(entities))
    for i, e := range entities {
        responses[i] = e.ToResponse()
    }
    return responses, nil
}

func (s *service) ListMyEntitiesPaginated(tenantID string, req *PageableMyEntityRequest) (*PageableMyEntityResponse, error) {
    page := req.Page
    size := req.Size
    if page < 1 {
        page = 1
    }
    if size < 1 {
        size = 10
    }
    if size > 100 {
        size = 100
    }

    all, err := s.repo.FindAll(tenantID, req.Filters)
    if err != nil {
        return nil, common.ErrMyEntityListFailed
    }

    totalItems := int64(len(all))
    totalPages := int32((totalItems + int64(size) - 1) / int64(size))
    start := int((page - 1) * size)
    end := int(page * size)

    if start >= len(all) {
        return &PageableMyEntityResponse{
            Page: page, Size: size,
            TotalPages: totalPages, TotalItems: totalItems,
            Data: []MyEntityResponse{},
        }, nil
    }
    if end > len(all) {
        end = len(all)
    }

    responses := make([]MyEntityResponse, end-start)
    for i, e := range all[start:end] {
        responses[i] = e.ToResponse()
    }

    return &PageableMyEntityResponse{
        Page: page, Size: size,
        TotalPages: totalPages, TotalItems: totalItems,
        Data: responses,
    }, nil
}

func (s *service) DeleteMyEntity(id, tenantID, userID string) error {
    entity, err := s.repo.FindByID(id, tenantID)
    if err != nil {
        return common.ErrMyEntityNotFound
    }

    entity.Active = false
    now := time.Now()
    entity.UpdatedAt = &now
    entity.UpdatedBy = userID

    return s.repo.Update(id, entity)
}

func (s *service) HealthCheck() bool {
    return s.repo.Health()
}
```

---

### `app/myentity/handler.go`

```go
package myentity

import (
    "net/http"

    "github.com/org/my-service/common"
    "github.com/org/my-service/internal/server/middleware"
    "github.com/gofiber/fiber/v2"
)

type Handler struct {
    service Service
}

func NewHandler(service Service) *Handler {
    return &Handler{service: service}
}

// CreateMyEntity godoc
// @Summary Create a new entity
// @Tags my-entities
// @Accept json
// @Produce json
// @Param entity body CreateMyEntityRequest true "Entity data"
// @Success 201 {object} MyEntityResponse
// @Failure 400 {object} common.ErrorException
// @Failure 500 {object} common.ErrorException
// @Router /my-entities [post]
func (h *Handler) CreateMyEntity(c *fiber.Ctx) error {
    var req CreateMyEntityRequest
    if err := c.BodyParser(&req); err != nil {
        return common.HttpRespondWithError(c, common.ErrMyEntityInvalidRequestBody)
    }

    loggedUser := middleware.GetLoggedUser(c)

    resp, err := h.service.CreateMyEntity(&req, loggedUser.TenantID, loggedUser.UserID)
    if err != nil {
        return common.HttpRespondWithError(c, err)
    }

    return c.Status(http.StatusCreated).JSON(resp)
}

// UpdateMyEntity godoc
// @Summary Update an entity
// @Tags my-entities
// @Accept json
// @Produce json
// @Param id path string true "Entity ID"
// @Param entity body UpdateMyEntityRequest true "Fields to update"
// @Success 200 {object} MyEntityResponse
// @Failure 400 {object} common.ErrorException
// @Failure 404 {object} common.ErrorException
// @Router /my-entities/{id} [put]
func (h *Handler) UpdateMyEntity(c *fiber.Ctx) error {
    id := c.Params("id")
    if id == "" {
        return common.HttpRespondWithError(c, common.ErrMyEntityIDRequired)
    }

    var req UpdateMyEntityRequest
    if err := c.BodyParser(&req); err != nil {
        return common.HttpRespondWithError(c, common.ErrMyEntityInvalidRequestBody)
    }

    loggedUser := middleware.GetLoggedUser(c)

    resp, err := h.service.UpdateMyEntity(id, &req, loggedUser.TenantID, loggedUser.UserID)
    if err != nil {
        return common.HttpRespondWithError(c, err)
    }

    return c.Status(http.StatusOK).JSON(resp)
}

// GetMyEntityByID godoc
// @Summary Get entity by ID
// @Tags my-entities
// @Produce json
// @Param id path string true "Entity ID"
// @Success 200 {object} MyEntityResponse
// @Failure 404 {object} common.ErrorException
// @Router /my-entities/{id} [get]
func (h *Handler) GetMyEntityByID(c *fiber.Ctx) error {
    id := c.Params("id")
    if id == "" {
        return common.HttpRespondWithError(c, common.ErrMyEntityIDRequired)
    }

    loggedUser := middleware.GetLoggedUser(c)

    resp, err := h.service.GetMyEntityByID(id, loggedUser.TenantID)
    if err != nil {
        return common.HttpRespondWithError(c, err)
    }

    return c.Status(http.StatusOK).JSON(resp)
}

// ListMyEntities godoc
// @Summary List entities
// @Tags my-entities
// @Produce json
// @Param name query string false "Filter by name (partial)"
// @Param active query bool false "Filter by active status"
// @Param status query string false "Filter by status"
// @Success 200 {array} MyEntityResponse
// @Router /my-entities [get]
func (h *Handler) ListMyEntities(c *fiber.Ctx) error {
    loggedUser := middleware.GetLoggedUser(c)

    var filters *MyEntityFilters

    nameParam  := c.Query("name")
    activeParam := c.Query("active")
    statusParam := c.Query("status")

    if nameParam != "" || activeParam != "" || statusParam != "" {
        filters = &MyEntityFilters{}
        if nameParam != "" {
            filters.Name = &nameParam
        }
        if activeParam != "" {
            active := activeParam == "true"
            filters.Active = &active
        }
        if statusParam != "" {
            s := StatusType(statusParam)
            filters.Status = &s
        }
    }

    resp, err := h.service.ListMyEntities(loggedUser.TenantID, filters)
    if err != nil {
        return common.HttpRespondWithError(c, err)
    }

    return c.Status(http.StatusOK).JSON(resp)
}

// ListMyEntitiesPaginated godoc
// @Summary List entities with pagination
// @Tags my-entities
// @Produce json
// @Param page query int false "Page (default: 1)"
// @Param size query int false "Page size (default: 10, max: 100)"
// @Success 200 {object} PageableMyEntityResponse
// @Router /my-entities/paginated [get]
func (h *Handler) ListMyEntitiesPaginated(c *fiber.Ctx) error {
    loggedUser := middleware.GetLoggedUser(c)

    req := PageableMyEntityRequest{
        Page: int32(c.QueryInt("page", 1)),
        Size: int32(c.QueryInt("size", 10)),
    }

    nameParam  := c.Query("name")
    activeParam := c.Query("active")

    if nameParam != "" || activeParam != "" {
        req.Filters = &MyEntityFilters{}
        if nameParam != "" {
            req.Filters.Name = &nameParam
        }
        if activeParam != "" {
            active := activeParam == "true"
            req.Filters.Active = &active
        }
    }

    resp, err := h.service.ListMyEntitiesPaginated(loggedUser.TenantID, &req)
    if err != nil {
        return common.HttpRespondWithError(c, err)
    }

    return c.Status(http.StatusOK).JSON(resp)
}

// DeleteMyEntity godoc
// @Summary Delete entity (soft delete)
// @Tags my-entities
// @Param id path string true "Entity ID"
// @Success 204
// @Failure 404 {object} common.ErrorException
// @Router /my-entities/{id} [delete]
func (h *Handler) DeleteMyEntity(c *fiber.Ctx) error {
    id := c.Params("id")
    if id == "" {
        return common.HttpRespondWithError(c, common.ErrMyEntityIDRequired)
    }

    loggedUser := middleware.GetLoggedUser(c)

    if err := h.service.DeleteMyEntity(id, loggedUser.TenantID, loggedUser.UserID); err != nil {
        return common.HttpRespondWithError(c, err)
    }

    return c.SendStatus(http.StatusNoContent)
}

// HealthCheck godoc
// @Summary Health check
// @Tags my-entities
// @Success 200 {object} map[string]bool
// @Router /my-entities/health [get]
func (h *Handler) HealthCheck(c *fiber.Ctx) error {
    return c.Status(http.StatusOK).JSON(fiber.Map{"healthy": h.service.HealthCheck()})
}
```

---

### `app/myentity/routes.go`

```go
package myentity

import (
    "github.com/org/my-service/cfg"
    mongoconn "github.com/org/my-service/internal/database/mongo"
    "github.com/org/my-service/internal/server/middleware"
    "github.com/gofiber/fiber/v2"
)

func RegisterRoutes(app *fiber.App, config *cfg.Environment) {
    db := mongoconn.GetDatabase(config.MongoURI, config.MongoDatabase)

    repo    := NewRepository(db)
    service := NewService(repo)
    handler := NewHandler(service)

    group := app.Group("/api/v1/my-entities")
    group.Use(middleware.JWTAuthMiddleware(config))
    group.Use(middleware.TenantContextMiddleware())
    group.Use(middleware.RequireTenantID())

    // Rotas específicas ANTES de /:id para evitar conflito
    group.Get("/health",    handler.HealthCheck)
    group.Get("/paginated",
        middleware.RequireAnyPermission(cfg.PERMISSION_MY_ENTITY_LIST, cfg.PERMISSION_MY_ENTITY_ADMIN),
        handler.ListMyEntitiesPaginated,
    )
    group.Get("/",
        middleware.RequireAnyPermission(cfg.PERMISSION_MY_ENTITY_LIST, cfg.PERMISSION_MY_ENTITY_ADMIN),
        handler.ListMyEntities,
    )
    group.Get("/:id",
        middleware.RequireAnyPermission(cfg.PERMISSION_MY_ENTITY_READ, cfg.PERMISSION_MY_ENTITY_ADMIN),
        handler.GetMyEntityByID,
    )
    group.Post("/",
        middleware.RequireAnyPermission(cfg.PERMISSION_MY_ENTITY_CREATE, cfg.PERMISSION_MY_ENTITY_ADMIN),
        handler.CreateMyEntity,
    )
    group.Put("/:id",
        middleware.RequireAnyPermission(cfg.PERMISSION_MY_ENTITY_UPDATE, cfg.PERMISSION_MY_ENTITY_ADMIN),
        handler.UpdateMyEntity,
    )
    group.Delete("/:id",
        middleware.RequireAnyPermission(cfg.PERMISSION_MY_ENTITY_DELETE, cfg.PERMISSION_MY_ENTITY_ADMIN),
        handler.DeleteMyEntity,
    )
}
```

---

## Multi-Tenancy

### Estratégia: campo `tenant_id` por documento (padrão adotado)

Todos os documentos de módulos tenant-scoped possuem o campo `tenant_id`. Toda query inclui `tenant_id` no filtro — garantindo isolamento em nível de aplicação.

```
// Documento no MongoDB
{
  "_id": "me_abc123",
  "tenant_id": "tenant_xyz",
  "active": true,
  "name": "Exemplo",
  ...
}
```

**Fluxo do tenant_id:**
```
JWT token → JWTAuthMiddleware (c.Locals["tenant_id"])
          → TenantContextMiddleware (resolve header/query para global:admin)
          → RequireTenantID (rejeita se vazio)
          → handler: middleware.GetLoggedUser(c).TenantID
          → service: recebe tenantID como parâmetro
          → repository: inclui tenant_id em todo bson.M{}
```

### Módulos globais (sem escopo de tenant)

Para entidades globais (ex.: catálogo de produtos, tabela de CEPs), omitir o campo `tenant_id` e remover os middlewares `TenantContextMiddleware` e `RequireTenantID` das rotas. O `FindAll` no repository não inclui filtro de tenant.

---

## Testes Unitários (`app/myentity/service_test.go`)

```go
package myentity

import (
    "errors"
    "testing"
    "time"
)

// Mock implementa a interface Repository em memória
type mockRepository struct {
    data map[string]*MyEntity
}

func newMockRepository() *mockRepository {
    return &mockRepository{data: make(map[string]*MyEntity)}
}

func (m *mockRepository) Create(e *MyEntity) error {
    if _, exists := m.data[e.ID]; exists {
        return errors.New("already exists")
    }
    m.data[e.ID] = e
    return nil
}

func (m *mockRepository) Update(id string, e *MyEntity) error {
    if _, exists := m.data[id]; !exists {
        return errors.New("not found")
    }
    m.data[id] = e
    return nil
}

func (m *mockRepository) FindByID(id, tenantID string) (*MyEntity, error) {
    e, ok := m.data[id]
    if !ok || e.TenantID != tenantID {
        return nil, errors.New("not found")
    }
    return e, nil
}

func (m *mockRepository) FindAll(tenantID string, filters *MyEntityFilters) ([]MyEntity, error) {
    var result []MyEntity
    for _, e := range m.data {
        if e.TenantID != tenantID {
            continue
        }
        if filters != nil {
            if filters.Active != nil && e.Active != *filters.Active {
                continue
            }
            if filters.Status != nil && e.Status != *filters.Status {
                continue
            }
        }
        result = append(result, *e)
    }
    return result, nil
}

func (m *mockRepository) Delete(id, tenantID string) error {
    e, err := m.FindByID(id, tenantID)
    if err != nil {
        return err
    }
    e.Active = false
    return m.Update(id, e)
}

func (m *mockRepository) Health() bool { return true }

// ---------------------------------------------------------------

const testTenantID = "tenant-test"
const testUserID   = "user-test"

func newRequest() *CreateMyEntityRequest {
    return &CreateMyEntityRequest{Name: "Entity Test", Status: StatusActive}
}

func TestCreateMyEntity(t *testing.T) {
    svc := NewService(newMockRepository())

    resp, err := svc.CreateMyEntity(newRequest(), testTenantID, testUserID)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if resp.Name != "Entity Test" {
        t.Errorf("expected name 'Entity Test', got '%s'", resp.Name)
    }
    if !resp.Active {
        t.Error("expected active=true")
    }
    if resp.TenantID != testTenantID {
        t.Errorf("expected tenant_id '%s', got '%s'", testTenantID, resp.TenantID)
    }
    if resp.CreatedBy != testUserID {
        t.Errorf("expected created_by '%s', got '%s'", testUserID, resp.CreatedBy)
    }
}

func TestGetMyEntityByID_NotFound(t *testing.T) {
    svc := NewService(newMockRepository())

    _, err := svc.GetMyEntityByID("invalid-id", testTenantID)
    if err == nil {
        t.Error("expected error for non-existent entity")
    }
}

func TestGetMyEntityByID_WrongTenant(t *testing.T) {
    svc := NewService(newMockRepository())

    created, _ := svc.CreateMyEntity(newRequest(), testTenantID, testUserID)

    _, err := svc.GetMyEntityByID(created.ID, "other-tenant")
    if err == nil {
        t.Error("expected error when accessing entity from different tenant")
    }
}

func TestUpdateMyEntity(t *testing.T) {
    svc := NewService(newMockRepository())

    created, _ := svc.CreateMyEntity(newRequest(), testTenantID, testUserID)

    newName := "Updated Name"
    updated, err := svc.UpdateMyEntity(created.ID, &UpdateMyEntityRequest{Name: &newName}, testTenantID, "user-2")
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if updated.Name != newName {
        t.Errorf("expected name '%s', got '%s'", newName, updated.Name)
    }
    if updated.UpdatedAt == nil {
        t.Error("expected updated_at to be set")
    }
    if updated.UpdatedBy != "user-2" {
        t.Errorf("expected updated_by 'user-2', got '%s'", updated.UpdatedBy)
    }
}

func TestDeleteMyEntity(t *testing.T) {
    svc := NewService(newMockRepository())

    created, _ := svc.CreateMyEntity(newRequest(), testTenantID, testUserID)

    if err := svc.DeleteMyEntity(created.ID, testTenantID, testUserID); err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    found, err := svc.GetMyEntityByID(created.ID, testTenantID)
    if err != nil {
        t.Fatalf("unexpected error after delete: %v", err)
    }
    if found.Active {
        t.Error("expected active=false after soft delete")
    }
}

func TestListMyEntities_WithFilters(t *testing.T) {
    svc := NewService(newMockRepository())

    svc.CreateMyEntity(&CreateMyEntityRequest{Name: "A", Status: StatusActive}, testTenantID, testUserID)
    svc.CreateMyEntity(&CreateMyEntityRequest{Name: "B", Status: StatusInactive}, testTenantID, testUserID)

    status := StatusActive
    result, err := svc.ListMyEntities(testTenantID, &MyEntityFilters{Status: &status})
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if len(result) != 1 {
        t.Errorf("expected 1 result, got %d", len(result))
    }
}

func TestListMyEntitiesPaginated(t *testing.T) {
    svc := NewService(newMockRepository())

    for i := 0; i < 25; i++ {
        svc.CreateMyEntity(&CreateMyEntityRequest{Name: "Entity", Status: StatusActive}, testTenantID, testUserID)
    }

    resp, err := svc.ListMyEntitiesPaginated(testTenantID, &PageableMyEntityRequest{Page: 1, Size: 10})
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if resp.TotalItems != 25 {
        t.Errorf("expected 25 total items, got %d", resp.TotalItems)
    }
    if resp.TotalPages != 3 {
        t.Errorf("expected 3 pages, got %d", resp.TotalPages)
    }
    if len(resp.Data) != 10 {
        t.Errorf("expected 10 items in page, got %d", len(resp.Data))
    }
}

func TestListMyEntitiesPaginated_OutOfRange(t *testing.T) {
    svc := NewService(newMockRepository())
    svc.CreateMyEntity(newRequest(), testTenantID, testUserID)

    resp, err := svc.ListMyEntitiesPaginated(testTenantID, &PageableMyEntityRequest{Page: 99, Size: 10})
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if len(resp.Data) != 0 {
        t.Errorf("expected empty data for out-of-range page, got %d", len(resp.Data))
    }
}

func TestListMyEntitiesPaginated_MaxSize(t *testing.T) {
    svc := NewService(newMockRepository())

    resp, err := svc.ListMyEntitiesPaginated(testTenantID, &PageableMyEntityRequest{Page: 1, Size: 500})
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if resp.Size != 100 {
        t.Errorf("expected size capped at 100, got %d", resp.Size)
    }
}

func TestListMyEntitiesPaginated_Defaults(t *testing.T) {
    svc := NewService(newMockRepository())

    resp, err := svc.ListMyEntitiesPaginated(testTenantID, &PageableMyEntityRequest{Page: 0, Size: 0})
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if resp.Page != 1 {
        t.Errorf("expected page default 1, got %d", resp.Page)
    }
    if resp.Size != 10 {
        t.Errorf("expected size default 10, got %d", resp.Size)
    }
}

func TestToResponse(t *testing.T) {
    now := time.Now()
    entity := &MyEntity{
        ID: "me_1", TenantID: testTenantID, Active: true,
        Name: "Test", Status: StatusActive, CreatedAt: now,
    }
    resp := entity.ToResponse()
    if resp.ID != entity.ID || resp.Name != entity.Name {
        t.Error("ToResponse fields mismatch")
    }
}

func TestHealthCheck(t *testing.T) {
    svc := NewService(newMockRepository())
    if !svc.HealthCheck() {
        t.Error("expected health=true")
    }
}
```

---

## Artefatos Bruno (`bruno/`)

### `bruno/bruno.json`

```json
{
  "version": "1",
  "name": "my-service",
  "type": "collection",
  "ignore": ["node_modules", ".git"]
}
```

### `bruno/environments/local.bru`

```
meta {
  name: local
  type: vars
}

vars {
  baseUrl: http://localhost:8080
  accessToken: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
}
```

### `bruno/myentity/create.bru`

```
meta {
  name: Create Entity
  type: http
  seq: 1
}

post {
  url: {{baseUrl}}/api/v1/my-entities
  body: json
  auth: bearer
}

auth:bearer {
  token: {{accessToken}}
}

body:json {
  {
    "name": "Entidade Exemplo",
    "status": "ACTIVE"
  }
}
```

### `bruno/myentity/list.bru`

```
meta {
  name: List Entities
  type: http
  seq: 2
}

get {
  url: {{baseUrl}}/api/v1/my-entities
  body: none
  auth: bearer
}

auth:bearer {
  token: {{accessToken}}
}

params:query {
  active: true
}
```

### `bruno/myentity/list-paginated.bru`

```
meta {
  name: List Entities Paginated
  type: http
  seq: 3
}

get {
  url: {{baseUrl}}/api/v1/my-entities/paginated
  body: none
  auth: bearer
}

auth:bearer {
  token: {{accessToken}}
}

params:query {
  page: 1
  size: 10
}
```

### `bruno/myentity/get-by-id.bru`

```
meta {
  name: Get Entity by ID
  type: http
  seq: 4
}

get {
  url: {{baseUrl}}/api/v1/my-entities/:id
  body: none
  auth: bearer
}

auth:bearer {
  token: {{accessToken}}
}

params:path {
  id: me_abc123
}
```

### `bruno/myentity/update.bru`

```
meta {
  name: Update Entity
  type: http
  seq: 5
}

put {
  url: {{baseUrl}}/api/v1/my-entities/:id
  body: json
  auth: bearer
}

auth:bearer {
  token: {{accessToken}}
}

params:path {
  id: me_abc123
}

body:json {
  {
    "name": "Nome Atualizado"
  }
}
```

### `bruno/myentity/delete.bru`

```
meta {
  name: Delete Entity
  type: http
  seq: 6
}

delete {
  url: {{baseUrl}}/api/v1/my-entities/:id
  body: none
  auth: bearer
}

auth:bearer {
  token: {{accessToken}}
}

params:path {
  id: me_abc123
}
```

---

## `.env.example`

```env
# Server
ENVIRONMENT=development
SERVER_PORT=8080
SERVER_HOST=0.0.0.0
SERVICE_NAME=my-service
LOG_LEVEL=info

# MongoDB
MONGO_URI=mongodb://localhost:27017
MONGO_DATABASE=my_service_db

# PostgreSQL (se aplicável)
# POSTGRES_DSN=postgres://user:pass@localhost:5432/my_service_db?sslmode=disable

# Redis
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0

# Auth
JWT_SECRET_KEY=supersecretkey_change_in_production
JWT_ACCESS_TOKEN_EXPIRY=15

# Chamada interna serviço-a-serviço (leitura/validação, um único segredo
# compartilhado por toda a plataforma — ver RequireInternalServiceKey)
INTERNAL_SERVICE_API_KEY=changeme
```

---

## `Dockerfile`

```dockerfile
FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o /app/bin/api ./cmd/api/api.go

# ---

FROM alpine:3.19

WORKDIR /app

COPY --from=builder /app/bin/api .

EXPOSE 8080

CMD ["./api"]
```

---

## `docker-compose.yml`

```yaml
version: '3.8'

services:
  api:
    build: .
    ports:
      - "8080:8080"
    env_file: .env
    depends_on:
      - mongo
      - redis
    restart: unless-stopped

  mongo:
    image: mongo:7
    ports:
      - "27017:27017"
    volumes:
      - mongo_data:/data/db
    restart: unless-stopped

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    restart: unless-stopped

  # PostgreSQL — descomentar se necessário
  # postgres:
  #   image: postgres:16-alpine
  #   ports:
  #     - "5432:5432"
  #   environment:
  #     POSTGRES_USER: user
  #     POSTGRES_PASSWORD: pass
  #     POSTGRES_DB: my_service_db
  #   volumes:
  #     - postgres_data:/var/lib/postgresql/data
  #   restart: unless-stopped

volumes:
  mongo_data:
  # postgres_data:
```

---

## `makefile`

```makefile
.PHONY: run build test test-coverage lint docker-up docker-down tidy

run:
	go run ./cmd/api/api.go

build:
	go build -o bin/api ./cmd/api/api.go

test:
	go test ./... -v -cover

test-coverage:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html

lint:
	golangci-lint run ./...

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

tidy:
	go mod tidy
```

---

## Checklist — Novo Projeto do Zero

- [ ] `go mod init github.com/org/my-service`
- [ ] Criar estrutura de pastas
- [ ] `cfg/cfg.go`, `cfg/config_env.go`, `cfg/constants.go`
- [ ] `common/error_helper.go`, `common/err_exceptions.go`, `common/pageable.go`
- [ ] `internal/runtime/runtime.go`, `internal/runtime/graceful_shutdown.go`
- [ ] `internal/database/mongo/connection.go`
- [ ] `internal/cache/redis/connection.go` (se usar cache)
- [ ] `internal/server/middleware/auth.go`
- [ ] `internal/server/server.go`
- [ ] `internal/server/router.go`
- [ ] `cmd/api/api.go`
- [ ] `.env.example` + `.env` local
- [ ] `Dockerfile` + `docker-compose.yml`
- [ ] `makefile`
- [ ] `bruno/bruno.json` + `bruno/environments/local.bru`
- [ ] `go mod tidy`

## Checklist — Novo Módulo

- [ ] `app/<modulo>/entity.go` — entidade, tipos, DTOs, `ToResponse()`, type aliases pageable
- [ ] `app/<modulo>/repository.go` — interface + implementação MongoDB
- [ ] `app/<modulo>/service.go` — interface + implementação com regras de negócio
- [ ] `app/<modulo>/handler.go` — handlers com godoc
- [ ] `app/<modulo>/routes.go` — wiring + rotas com middlewares e permissões
- [ ] `app/<modulo>/service_test.go` — cobertura ≥ 90%
- [ ] Bloco de erros adicionado em `common/err_exceptions.go`
- [ ] Permissões adicionadas em `cfg/constants.go`
- [ ] `RegisterRoutes` adicionado em `internal/server/router.go`
- [ ] Artefatos Bruno em `bruno/<modulo>/` (um `.bru` por endpoint)
- [ ] Novas env vars em `cfg/config_env.go` e `.env.example`
