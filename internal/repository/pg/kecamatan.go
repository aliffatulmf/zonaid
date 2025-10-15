package pg

import (
	"context"

	"github.com/aliffatulmf/zonaid/internal/domain"
	"github.com/aliffatulmf/zonaid/pkg/mem"
)

type KecamatanRepositoryImpl struct {
	Pool PgQuery
}

func (r *KecamatanRepositoryImpl) estimateRowsLength(ctx context.Context, query string, args ...any) (int, error) {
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

func (r *KecamatanRepositoryImpl) query(ctx context.Context, query string, args ...interface{}) ([]domain.Kecamatan, error) {
	rowsLen, err := r.estimateRowsLength(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	rows, err := r.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	buf := mem.NewBufferArray[domain.Kecamatan](rowsLen)
	for rows.Next() {
		var e domain.Kecamatan
		if err := rows.Scan(&e.ID, &e.Code, &e.Name, &e.KotaCode, &e.CreatedAt, &e.UpdatedAt); err != nil {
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

func (r *KecamatanRepositoryImpl) Fetch(ctx context.Context) ([]domain.Kecamatan, error) {
	query := `SELECT id, code, name, kota_code, created_at, updated_at FROM kecamatan ORDER BY id`
	return r.query(ctx, query)
}

func (r *KecamatanRepositoryImpl) FetchByKotaCode(ctx context.Context, code int) ([]domain.Kecamatan, error) {
	query := `SELECT id, code, name, kota_code, created_at, updated_at FROM kecamatan WHERE kota_code IN (SELECT code FROM kota WHERE code = $1) ORDER BY id`
	return r.query(ctx, query, code)
}

func NewKecamatanRepository(pool PgQuery) *KecamatanRepositoryImpl {
	return &KecamatanRepositoryImpl{Pool: pool}
}
