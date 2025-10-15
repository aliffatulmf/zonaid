package mocks

import (
	"context"

	"github.com/aliffatulmf/zonaid/internal/domain"
	"github.com/stretchr/testify/mock"
)

type KotaRepositoryMock struct {
	mock.Mock
}

func (m *KotaRepositoryMock) Fetch(ctx context.Context) ([]domain.Kota, error) {
	args := m.Called(ctx)
	return args.Get(0).([]domain.Kota), args.Error(1)
}

func (m *KotaRepositoryMock) FetchByProvinsiCode(ctx context.Context, code int) ([]domain.Kota, error) {
	args := m.Called(ctx, code)
	return args.Get(0).([]domain.Kota), args.Error(1)
}
