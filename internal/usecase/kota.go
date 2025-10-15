package usecase

import (
	"context"

	"github.com/aliffatulmf/zonaid/internal/domain"
)

type KotaRepository interface {
	FetchByProvinsiCode(ctx context.Context, code int) ([]domain.Kota, error)
}

type KotaUseCase struct {
	repo KotaRepository
}

func (s *KotaUseCase) FetchByProvinsiCode(ctx context.Context, code int) ([]domain.Kota, error) {
	return s.repo.FetchByProvinsiCode(ctx, code)
}

func NewKotaUseCase(repo KotaRepository) *KotaUseCase {
	return &KotaUseCase{repo}
}
