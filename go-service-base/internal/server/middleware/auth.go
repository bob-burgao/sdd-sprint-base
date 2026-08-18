package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/passadocar/go-service-base/cfg"
	"github.com/passadocar/go-service-base/common"
)

// Claims segue o padrão de docs/reference/GO_API_CONTEXT.md. tenant_id fica
// vazio para módulos que ainda não têm multi-tenancy — populado assim que o
// fluxo de login/context-switch do projeto concreto existir.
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
	authorizationHeader      = "Authorization"
	bearerPrefix             = "Bearer "
	internalServiceKeyHeader = "X-Internal-Api-Key"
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
