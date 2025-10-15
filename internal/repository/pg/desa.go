package pg

import (
	"context"

	"github.com/aliffatulmf/zonaid/internal/domain"
	"github.com/aliffatulmf/zonaid/pkg/mem"
)

type DesaRepositoryImpl struct {
	Pool PgQuery
}

func (r *DesaRepositoryImpl) estimateRowsLength(ctx context.Context, query string, args ...any) (int, error) {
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

func (r *DesaRepositoryImpl) query(ctx context.Context, query string, args ...interface{}) ([]domain.Desa, error) {
	rowsLen, err := r.estimateRowsLength(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	rows, err := r.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	buf := mem.NewBufferArray[domain.Desa](rowsLen)
	for rows.Next() {
		var e domain.Desa
		if err := rows.Scan(&e.ID, &e.Code, &e.Name, &e.ZipCode, &e.KecamatanCode, &e.CreatedAt, &e.UpdatedAt); err != nil {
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

func (r *DesaRepositoryImpl) Fetch(ctx context.Context) ([]domain.Desa, error) {
	query := `SELECT id, code, name, kodepos, kecamatan_code, created_at, updated_at FROM desa ORDER BY id`
	return r.query(ctx, query)
}

func (r *DesaRepositoryImpl) FetchByKecamatanCode(ctx context.Context, code int) ([]domain.Desa, error) {
	query := `SELECT id, code, name, kodepos, kecamatan_code, created_at, updated_at FROM desa WHERE kecamatan_code IN (SELECT code FROM kecamatan WHERE code = $1) ORDER BY id`
	return r.query(ctx, query, code)
}

func NewDesaRepository(pool PgQuery) *DesaRepositoryImpl {
	return &DesaRepositoryImpl{Pool: pool}
}
