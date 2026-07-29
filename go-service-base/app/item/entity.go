package item

// Item é a entidade persistida na tabela `items` — módulo de exemplo que
// demonstra o padrão entity → repository → service → handler → routes (ver
// docs/features/sprints/sprint-00-exemplo/features/new-item.md).
type Item struct {
	ID   string
	Name string
	Code string
}

type CreateItemRequest struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

type ItemResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
}

// ItemFilters compõe os filtros opcionais de find-items-paginated — campos
// vazios significam "sem filtro" (não aplicados na query).
type ItemFilters struct {
	Name string
	Code string
}

func (i *Item) ToResponse() ItemResponse {
	return ItemResponse{
		ID:   i.ID,
		Name: i.Name,
		Code: i.Code,
	}
}
