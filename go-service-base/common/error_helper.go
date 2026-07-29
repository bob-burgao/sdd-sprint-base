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
