package item

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"
	"github.com/passadocar/go-service-base/common"
)

const uniqueViolationCode = "23505"

// itemsCodeUniqueConstraint é o nome da constraint `UNIQUE (code)` de
// `items` (ver db/schema.sql).
const itemsCodeUniqueConstraint = "items_code_key"

type Repository interface {
	Create(name, code string) (*Item, error)
	ExistsByCode(code string) (bool, error)
	FindByID(id string) (*Item, error)
	FindAllPaginated(filters *ItemFilters, page, size int32) ([]Item, int64, error)
	Health() bool
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

// ExistsByCode verifica duplicidade de code antes do INSERT.
func (r *repository) ExistsByCode(code string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM items WHERE code = $1)`
	if err := r.db.QueryRowContext(ctx, query, code).Scan(&exists); err != nil {
		return false, common.ErrItemCreateFailed
	}
	return exists, nil
}

// Create persiste o item. Se o INSERT falhar por violação da UNIQUE (code)
// — condição de corrida com ExistsByCode —, mapeia para ITEM_002, não
// ITEM_003.
func (r *repository) Create(name, code string) (*Item, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	it := &Item{Name: name, Code: code}

	query := `
		INSERT INTO items (name, code)
		VALUES ($1, $2)
		RETURNING id
	`

	err := r.db.QueryRowContext(ctx, query, name, code).Scan(&it.ID)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == uniqueViolationCode && pqErr.Constraint == itemsCodeUniqueConstraint {
			return nil, common.ErrItemNameAlreadyExists
		}
		return nil, common.ErrItemCreateFailed
	}

	return it, nil
}

// FindByID busca um item por id.
func (r *repository) FindByID(id string) (*Item, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var it Item
	query := `SELECT id, name, code FROM items WHERE id = $1`
	err := r.db.QueryRowContext(ctx, query, id).Scan(&it.ID, &it.Name, &it.Code)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, common.ErrItemNotFound
	}
	if err != nil {
		return nil, common.ErrItemFindFailed
	}
	return &it, nil
}

// FindAllPaginated busca items com filtros opcionais name (ILIKE parcial) e
// code (exato), combinados com AND, e paginação feita no próprio SQL
// (LIMIT/OFFSET + COUNT(*) separado).
func (r *repository) FindAllPaginated(filters *ItemFilters, page, size int32) ([]Item, int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conditions := []string{"1=1"}
	args := []interface{}{}

	if filters != nil && filters.Name != "" {
		args = append(args, "%"+filters.Name+"%")
		conditions = append(conditions, fmt.Sprintf("name ILIKE $%d", len(args)))
	}
	if filters != nil && filters.Code != "" {
		args = append(args, filters.Code)
		conditions = append(conditions, fmt.Sprintf("code = $%d", len(args)))
	}

	whereClause := strings.Join(conditions, " AND ")

	var totalItems int64
	countQuery := "SELECT COUNT(*) FROM items WHERE " + whereClause
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&totalItems); err != nil {
		return nil, 0, common.ErrItemFindAllFailed
	}

	limitArgs := append(args, size, (page-1)*size)
	query := fmt.Sprintf(
		"SELECT id, name, code FROM items WHERE %s ORDER BY name ASC LIMIT $%d OFFSET $%d",
		whereClause, len(limitArgs)-1, len(limitArgs),
	)

	rows, err := r.db.QueryContext(ctx, query, limitArgs...)
	if err != nil {
		return nil, 0, common.ErrItemFindAllFailed
	}
	defer rows.Close()

	items := make([]Item, 0, size)
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.ID, &it.Name, &it.Code); err != nil {
			return nil, 0, common.ErrItemFindAllFailed
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, common.ErrItemFindAllFailed
	}

	return items, totalItems, nil
}

func (r *repository) Health() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return r.db.PingContext(ctx) == nil
}
