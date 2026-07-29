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

// NormalizePage aplica os defaults e o teto de paginação: page<1->defaultPage,
// size<1->defaultSize, size>maxSize->maxSize.
func NormalizePage(page, size, defaultPage, defaultSize, maxSize int32) (int32, int32) {
	if page < 1 {
		page = defaultPage
	}
	if size < 1 {
		size = defaultSize
	} else if size > maxSize {
		size = maxSize
	}
	return page, size
}

// CalculateTotalPages arredonda totalItems/size para cima.
func CalculateTotalPages(totalItems int64, size int32) int32 {
	totalPages := int32(totalItems / int64(size))
	if totalItems%int64(size) != 0 {
		totalPages++
	}
	return totalPages
}
