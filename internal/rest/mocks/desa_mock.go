package mocks

import (
	"context"

	"github.com/aliffatulmf/zonaid/internal/domain"
	"github.com/stretchr/testify/mock"
)

type DesaUseCaseMock struct {
	mock.Mock
}

func (m *DesaUseCaseMock) Fetch(ctx context.Context) ([]domain.Desa, error) {
	args := m.Called(ctx)
	return args.Get(0).([]domain.Desa), args.Error(1)
}

func (m *DesaUseCaseMock) FetchByKecamatanCode(ctx context.Context, code int) ([]domain.Desa, error) {
	args := m.Called(ctx, code)
	return args.Get(0).([]domain.Desa), args.Error(1)
}
