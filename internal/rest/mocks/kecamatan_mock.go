package mocks

import (
	"context"

	"github.com/aliffatulmf/zonaid/internal/domain"
	"github.com/stretchr/testify/mock"
)

type KecamatanUseCaseMock struct {
	mock.Mock
}

func (m *KecamatanUseCaseMock) Fetch(ctx context.Context) ([]domain.Kecamatan, error) {
	args := m.Called(ctx)
	return args.Get(0).([]domain.Kecamatan), args.Error(1)
}

func (m *KecamatanUseCaseMock) FetchByKotaCode(ctx context.Context, code int) ([]domain.Kecamatan, error) {
	args := m.Called(ctx, code)
	return args.Get(0).([]domain.Kecamatan), args.Error(1)
}
