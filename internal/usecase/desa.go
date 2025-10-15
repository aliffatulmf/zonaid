package usecase

import (
	"context"

	"github.com/aliffatulmf/zonaid/internal/domain"
)

type DesaRepository interface {
	FetchByKecamatanCode(ctx context.Context, code int) ([]domain.Desa, error)
}

type DesaUseCase struct {
	repo DesaRepository
}

func (s *DesaUseCase) FetchByKecamatanCode(ctx context.Context, code int) ([]domain.Desa, error) {
	return s.repo.FetchByKecamatanCode(ctx, code)
}

func NewDesaUseCase(repo DesaRepository) *DesaUseCase {
	return &DesaUseCase{repo}
}
