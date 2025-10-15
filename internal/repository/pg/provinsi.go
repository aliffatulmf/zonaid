package pg

import (
	"context"

	"github.com/aliffatulmf/zonaid/internal/domain"
	"github.com/aliffatulmf/zonaid/pkg/mem"
)

type ProvinsiRepository struct {
	Pool PgQuery
}

func (r *ProvinsiRepository) estimateRowsLength(ctx context.Context, query string, args ...any) (int, error) {
	countQuery, err := BuildCountQuery(query)
	if err != nil {
		return 0, err
	}

	var rowsLen int
	err = r.Pool.QueryRow(ctx, countQuery, args...).Scan(&rowsLen)
	if err != nil {
		return 0, err
	}

	return rowsLen, nil
}

func (r *ProvinsiRepository) query(ctx context.Context, query string, args ...any) ([]domain.Provinsi, error) {
	rowsLen, err := r.estimateRowsLength(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	rows, err := r.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	buf := mem.NewBufferArray[domain.Provinsi](rowsLen)
	for rows.Next() {
		var e domain.Provinsi
		if err := rows.Scan(&e.ID, &e.Code, &e.Name, &e.CreatedAt, &e.UpdatedAt); err != nil {
			return nil, err
		}

		buf.PushUnchecked(e)
	}
	rows.Close()

	if rows.Err() != nil {
		return nil, err
	}

	return buf.Get(), nil
}

func (r *ProvinsiRepository) Fetch(ctx context.Context) ([]domain.Provinsi, error) {
	query := `SELECT id, code, name, created_at, updated_at FROM provinsi ORDER BY id`
	return r.query(ctx, query)
}

func NewProvinsiRepository(pool PgQuery) *ProvinsiRepository {
	return &ProvinsiRepository{Pool: pool}
}
