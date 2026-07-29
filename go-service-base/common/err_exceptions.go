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
// Erros do módulo Item (módulo de exemplo) — prefixo ITEM_, numeração
// sequencial a partir de ITEM_001 (ver
// docs/features/sprints/sprint-00-exemplo/features/new-item.md § Erros
// possíveis). Ao adicionar um erro novo neste ou em outro bloco, confira o
// último número em uso do prefixo antes de numerar — nunca reutilizar.
// -----------------------------------------------------------------
var (
	ErrItemRequiredField = &ErrorException{
		HTTPCode: http.StatusBadRequest, Message: "Required field missing or empty", InternalCode: "ITEM_001",
	}
	ErrItemNameAlreadyExists = &ErrorException{
		HTTPCode: http.StatusConflict, Message: "Item name already registered", InternalCode: "ITEM_002",
	}
	ErrItemCreateFailed = &ErrorException{
		HTTPCode: http.StatusInternalServerError, Message: "Failed to create item", InternalCode: "ITEM_003",
	}
	ErrItemIDRequired = &ErrorException{
		HTTPCode: http.StatusBadRequest, Message: "Item id is required", InternalCode: "ITEM_004",
	}
	ErrItemNotFound = &ErrorException{
		HTTPCode: http.StatusNotFound, Message: "Item not found", InternalCode: "ITEM_005",
	}
	ErrItemFindFailed = &ErrorException{
		HTTPCode: http.StatusInternalServerError, Message: "Failed to find item", InternalCode: "ITEM_006",
	}
	ErrItemFindAllFailed = &ErrorException{
		HTTPCode: http.StatusInternalServerError, Message: "Failed to list items", InternalCode: "ITEM_007",
	}
)
