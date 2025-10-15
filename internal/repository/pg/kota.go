package pg

import (
	"context"

	"github.com/aliffatulmf/zonaid/internal/domain"
	"github.com/aliffatulmf/zonaid/pkg/mem"
)

type KotaRepositoryImpl struct {
	Pool PgQuery
}

func (r *KotaRepositoryImpl) estimateRowsLength(ctx context.Context, query string, args ...any) (int, error) {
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

func (r *KotaRepositoryImpl) query(ctx context.Context, query string, args ...interface{}) ([]domain.Kota, error) {
	rowsLen, err := r.estimateRowsLength(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	rows, err := r.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	buf := mem.NewBufferArray[domain.Kota](rowsLen)
	for rows.Next() {
		var e domain.Kota
		if err := rows.Scan(&e.ID, &e.Code, &e.Name, &e.ProvinsiCode, &e.CreatedAt, &e.UpdatedAt); err != nil {
			return nil, err
		}

		buf.PushUnchecked(e)
	}
	rows.Close()

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return buf.Get(), nil
}

func (r *KotaRepositoryImpl) Fetch(ctx context.Context) ([]domain.Kota, error) {
	query := `SELECT id, code, name, provinsi_code, created_at, updated_at FROM kota ORDER BY id`
	return r.query(ctx, query)
}

func (r *KotaRepositoryImpl) FetchByProvinsiCode(ctx context.Context, code int) ([]domain.Kota, error) {
	query := `SELECT id, code, name, provinsi_code, created_at, updated_at FROM kota WHERE provinsi_code IN (SELECT code FROM provinsi WHERE code = $1) ORDER BY id`
	return r.query(ctx, query, code)
}

func NewKotaRepository(pool PgQuery) *KotaRepositoryImpl {
	return &KotaRepositoryImpl{Pool: pool}
}
