package usecase

import (
	"context"

	"github.com/aliffatulmf/zonaid/internal/domain"
)

type ProvinceRepository interface {
	Fetch(ctx context.Context) ([]domain.Provinsi, error)
}

type ProvinceUseCase struct {
	repo ProvinceRepository
}

func (s *ProvinceUseCase) Fetch(ctx context.Context) ([]domain.Provinsi, error) {
	return s.repo.Fetch(ctx)
}

func NewProvinceUseCase(repo ProvinceRepository) *ProvinceUseCase {
	return &ProvinceUseCase{repo}
}
