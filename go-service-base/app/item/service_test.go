package item

import (
	"errors"
	"strings"
	"testing"

	"github.com/passadocar/go-service-base/common"
)

// mockRepository implementa Repository em memória.
type mockRepository struct {
	byCode      map[string]*Item
	byID        map[string]*Item
	createErr   error
	existsErr   error
	findByIDErr error
	findAllErr  error
	healthy     bool
	nextID      int
}

func newMockRepository() *mockRepository {
	return &mockRepository{
		byCode:  make(map[string]*Item),
		byID:    make(map[string]*Item),
		healthy: true,
	}
}

func (m *mockRepository) Create(name, code string) (*Item, error) {
	if m.createErr != nil {
		return nil, m.createErr
	}
	if _, exists := m.byCode[code]; exists {
		return nil, common.ErrItemNameAlreadyExists
	}
	m.nextID++
	created := &Item{ID: "item_" + code, Name: name, Code: code}
	m.byCode[code] = created
	m.byID[created.ID] = created
	return created, nil
}

func (m *mockRepository) ExistsByCode(code string) (bool, error) {
	if m.existsErr != nil {
		return false, m.existsErr
	}
	_, ok := m.byCode[code]
	return ok, nil
}

func (m *mockRepository) FindByID(id string) (*Item, error) {
	if m.findByIDErr != nil {
		return nil, m.findByIDErr
	}
	it, ok := m.byID[id]
	if !ok {
		return nil, common.ErrItemNotFound
	}
	return it, nil
}

func (m *mockRepository) FindAllPaginated(filters *ItemFilters, page, size int32) ([]Item, int64, error) {
	if m.findAllErr != nil {
		return nil, 0, m.findAllErr
	}

	matched := make([]Item, 0, len(m.byID))
	for _, it := range m.byID {
		if filters != nil && filters.Name != "" && !strings.Contains(strings.ToLower(it.Name), strings.ToLower(filters.Name)) {
			continue
		}
		if filters != nil && filters.Code != "" && it.Code != filters.Code {
			continue
		}
		matched = append(matched, *it)
	}

	total := int64(len(matched))
	start := int((page - 1) * size)
	end := start + int(size)
	if start >= len(matched) {
		return []Item{}, total, nil
	}
	if end > len(matched) {
		end = len(matched)
	}
	return matched[start:end], total, nil
}

func (m *mockRepository) Health() bool {
	return m.healthy
}

// -----------------------------------------------------------------

func newCreateRequest() *CreateItemRequest {
	return &CreateItemRequest{Name: "Example item", Code: "item:example"}
}

func TestCreateItem(t *testing.T) {
	svc := NewService(newMockRepository())

	resp, err := svc.CreateItem(newCreateRequest())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Name != "Example item" {
		t.Errorf("expected name 'Example item', got '%s'", resp.Name)
	}
	if resp.Code != "item:example" {
		t.Errorf("expected code 'item:example', got '%s'", resp.Code)
	}
}

func TestCreateItem_RequiredFields(t *testing.T) {
	svc := NewService(newMockRepository())

	_, err := svc.CreateItem(&CreateItemRequest{Name: "", Code: ""})
	if !errors.Is(err, common.ErrItemRequiredField) {
		t.Errorf("expected ErrItemRequiredField, got %v", err)
	}
}

func TestCreateItem_NameAlreadyExists(t *testing.T) {
	svc := NewService(newMockRepository())

	if _, err := svc.CreateItem(newCreateRequest()); err != nil {
		t.Fatalf("unexpected error on first create: %v", err)
	}

	_, err := svc.CreateItem(newCreateRequest())
	if !errors.Is(err, common.ErrItemNameAlreadyExists) {
		t.Errorf("expected ErrItemNameAlreadyExists, got %v", err)
	}
}

func TestGetItemByID(t *testing.T) {
	svc := NewService(newMockRepository())

	created, _ := svc.CreateItem(newCreateRequest())

	resp, err := svc.GetItemByID(created.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.ID != created.ID {
		t.Errorf("expected id '%s', got '%s'", created.ID, resp.ID)
	}
}

func TestGetItemByID_Required(t *testing.T) {
	svc := NewService(newMockRepository())

	_, err := svc.GetItemByID("")
	if !errors.Is(err, common.ErrItemIDRequired) {
		t.Errorf("expected ErrItemIDRequired, got %v", err)
	}
}

func TestGetItemByID_NotFound(t *testing.T) {
	svc := NewService(newMockRepository())

	_, err := svc.GetItemByID("does-not-exist")
	if !errors.Is(err, common.ErrItemNotFound) {
		t.Errorf("expected ErrItemNotFound, got %v", err)
	}
}

func TestFindItemsPaginated_Defaults(t *testing.T) {
	svc := NewService(newMockRepository())

	resp, err := svc.FindItemsPaginated(nil, 0, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Page != defaultPage {
		t.Errorf("expected page default %d, got %d", defaultPage, resp.Page)
	}
	if resp.Size != defaultSize {
		t.Errorf("expected size default %d, got %d", defaultSize, resp.Size)
	}
}

func TestFindItemsPaginated_MaxSize(t *testing.T) {
	svc := NewService(newMockRepository())

	resp, err := svc.FindItemsPaginated(nil, 1, 500)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Size != maxSize {
		t.Errorf("expected size capped at %d, got %d", maxSize, resp.Size)
	}
}

func TestFindItemsPaginated_WithFilters(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo)

	svc.CreateItem(&CreateItemRequest{Name: "Alpha", Code: "item:alpha"})
	svc.CreateItem(&CreateItemRequest{Name: "Beta", Code: "item:beta"})

	resp, err := svc.FindItemsPaginated(&ItemFilters{Name: "alp"}, 1, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.TotalItems != 1 {
		t.Errorf("expected 1 result, got %d", resp.TotalItems)
	}
}

func TestHealthCheck(t *testing.T) {
	svc := NewService(newMockRepository())

	if !svc.HealthCheck() {
		t.Error("expected healthy=true")
	}
}
