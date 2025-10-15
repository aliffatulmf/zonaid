package usecase

import (
	"context"

	"github.com/aliffatulmf/zonaid/internal/domain"
)

type KecamatanRepository interface {
	FetchByKotaCode(ctx context.Context, code int) ([]domain.Kecamatan, error)
}

type KecamatanUseCase struct {
	repo KecamatanRepository
}

func (s *KecamatanUseCase) FetchByKotaCode(ctx context.Context, code int) ([]domain.Kecamatan, error) {
	return s.repo.FetchByKotaCode(ctx, code)
}

func NewKecamatanUseCase(repo KecamatanRepository) *KecamatanUseCase {
	return &KecamatanUseCase{repo}
}
