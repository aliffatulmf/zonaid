package mocks

import (
	"context"

	"github.com/aliffatulmf/zonaid/internal/domain"
	"github.com/stretchr/testify/mock"
)

type DesaRepositoryMock struct {
	mock.Mock
}

func (m *DesaRepositoryMock) Fetch(ctx context.Context) ([]domain.Desa, error) {
	args := m.Called(ctx)
	return args.Get(0).([]domain.Desa), args.Error(1)
}

func (m *DesaRepositoryMock) FetchByKecamatanCode(ctx context.Context, code int) ([]domain.Desa, error) {
	args := m.Called(ctx, code)
	return args.Get(0).([]domain.Desa), args.Error(1)
}
