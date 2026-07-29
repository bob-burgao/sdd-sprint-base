package item

import "github.com/passadocar/go-service-base/common"

const (
	minNameLength = 2
	maxNameLength = 100
	maxCodeLength = 100

	defaultPage = 1
	defaultSize = 10
	maxSize     = 100
)

type Service interface {
	CreateItem(req *CreateItemRequest) (*ItemResponse, error)
	GetItemByID(id string) (*ItemResponse, error)
	FindItemsPaginated(filters *ItemFilters, page, size int32) (*common.PageableResponse[ItemResponse], error)
	HealthCheck() bool
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

// CreateItem valida -> verifica duplicidade de code -> persiste -> mapeia
// violação da UNIQUE (condição de corrida) para ITEM_002 em vez de ITEM_003
// (feito no repository).
func (s *service) CreateItem(req *CreateItemRequest) (*ItemResponse, error) {
	if err := validateCreateItemRequest(req); err != nil {
		return nil, err
	}

	codeExists, err := s.repo.ExistsByCode(req.Code)
	if err != nil {
		return nil, err
	}
	if codeExists {
		return nil, common.ErrItemNameAlreadyExists
	}

	created, err := s.repo.Create(req.Name, req.Code)
	if err != nil {
		return nil, err
	}

	resp := created.ToResponse()
	return &resp, nil
}

func (s *service) GetItemByID(id string) (*ItemResponse, error) {
	if id == "" {
		return nil, common.ErrItemIDRequired
	}

	it, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	resp := it.ToResponse()
	return &resp, nil
}

// FindItemsPaginated normaliza page/size (page<1->1, size<1->10,
// size>100->100), busca a página filtrada e monta o
// PageableResponse[ItemResponse].
func (s *service) FindItemsPaginated(filters *ItemFilters, page, size int32) (*common.PageableResponse[ItemResponse], error) {
	page, size = common.NormalizePage(page, size, defaultPage, defaultSize, maxSize)

	items, totalItems, err := s.repo.FindAllPaginated(filters, page, size)
	if err != nil {
		return nil, err
	}

	data := make([]ItemResponse, 0, len(items))
	for i := range items {
		data = append(data, items[i].ToResponse())
	}

	return &common.PageableResponse[ItemResponse]{
		Page:       page,
		Size:       size,
		TotalPages: common.CalculateTotalPages(totalItems, size),
		TotalItems: totalItems,
		Data:       data,
	}, nil
}

func (s *service) HealthCheck() bool {
	return s.repo.Health()
}

func validateCreateItemRequest(req *CreateItemRequest) error {
	if req.Name == "" || req.Code == "" {
		return common.ErrItemRequiredField
	}
	if len(req.Name) < minNameLength || len(req.Name) > maxNameLength {
		return common.ErrItemRequiredField
	}
	if len(req.Code) > maxCodeLength {
		return common.ErrItemRequiredField
	}
	return nil
}
