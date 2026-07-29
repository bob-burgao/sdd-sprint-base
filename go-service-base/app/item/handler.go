package item

import (
	"net/http"

	"github.com/passadocar/go-service-base/common"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// CreateItem godoc
// @Summary Create a new item
// @Tags items
// @Accept json
// @Produce json
// @Param item body CreateItemRequest true "Item data"
// @Success 201 {object} ItemResponse
// @Failure 400 {object} common.ErrorException
// @Failure 403 {object} common.ErrorException
// @Failure 409 {object} common.ErrorException
// @Failure 500 {object} common.ErrorException
// @Router /api/v1/items [post]
func (h *Handler) CreateItem(c *fiber.Ctx) error {
	var req CreateItemRequest
	if err := c.BodyParser(&req); err != nil {
		return common.HttpRespondWithError(c, common.ErrItemRequiredField)
	}

	resp, err := h.service.CreateItem(&req)
	if err != nil {
		return common.HttpRespondWithError(c, err)
	}

	return c.Status(http.StatusCreated).JSON(resp)
}

// GetItemByID godoc
// @Summary Get an item by id
// @Tags items
// @Produce json
// @Param id path string true "Item ID"
// @Success 200 {object} ItemResponse
// @Failure 400 {object} common.ErrorException
// @Failure 401 {object} common.ErrorException
// @Failure 404 {object} common.ErrorException
// @Failure 500 {object} common.ErrorException
// @Router /api/v1/items/{id} [get]
func (h *Handler) GetItemByID(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return common.HttpRespondWithError(c, common.ErrItemIDRequired)
	}

	resp, err := h.service.GetItemByID(id)
	if err != nil {
		return common.HttpRespondWithError(c, err)
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// FindItemsPaginated godoc
// @Summary List items, paginated and filterable by name/code
// @Tags items
// @Produce json
// @Param page query int false "Page number (default 1)"
// @Param size query int false "Page size (default 10, max 100)"
// @Param name query string false "Partial name filter"
// @Param code query string false "Exact code filter"
// @Success 200 {object} common.PageableResponse[ItemResponse]
// @Failure 401 {object} common.ErrorException
// @Failure 500 {object} common.ErrorException
// @Router /api/v1/items/paginated [get]
func (h *Handler) FindItemsPaginated(c *fiber.Ctx) error {
	page := c.QueryInt("page", defaultPage)
	size := c.QueryInt("size", defaultSize)

	filters := &ItemFilters{
		Name: c.Query("name"),
		Code: c.Query("code"),
	}

	resp, err := h.service.FindItemsPaginated(filters, int32(page), int32(size))
	if err != nil {
		return common.HttpRespondWithError(c, err)
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// HealthCheck godoc
// @Summary Health check
// @Tags items
// @Success 200 {object} map[string]bool
// @Router /api/v1/items/health [get]
func (h *Handler) HealthCheck(c *fiber.Ctx) error {
	return c.Status(http.StatusOK).JSON(fiber.Map{"healthy": h.service.HealthCheck()})
}
