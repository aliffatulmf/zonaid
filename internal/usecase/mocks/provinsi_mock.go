package mocks

import (
	"context"

	"github.com/aliffatulmf/zonaid/internal/domain"
	"github.com/stretchr/testify/mock"
)

type ProvinsiRepositoryMock struct {
	mock.Mock
}

func (m *ProvinsiRepositoryMock) Fetch(ctx context.Context) ([]domain.Provinsi, error) {
	args := m.Called(ctx)
	return args.Get(0).([]domain.Provinsi), args.Error(1)
}
