package mocks

import (
	"context"

	"github.com/aliffatulmf/zonaid/internal/domain"
	"github.com/stretchr/testify/mock"
)

type KotaUseCaseMock struct {
	mock.Mock
}

func (m *KotaUseCaseMock) FetchByProvinsiCode(ctx context.Context, code int) ([]domain.Kota, error) {
	args := m.Called(ctx, code)
	return args.Get(0).([]domain.Kota), args.Error(1)
}
