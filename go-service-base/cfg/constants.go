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

// Permissões do módulo Item (módulo de exemplo — ver
// docs/features/sprints/sprint-00-exemplo/features/new-item.md). Ao criar um
// módulo novo, siga o mesmo padrão: <modulo>:<acao> + um bloco const próprio.
const (
	PERMISSION_ITEM_CREATE = "item:create"
	PERMISSION_ITEM_LIST   = "item:list"
	PERMISSION_ITEM_ADMIN  = "item:admin"
)
