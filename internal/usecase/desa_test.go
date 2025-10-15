package usecase_test

import (
	"context"
	"testing"

	"github.com/aliffatulmf/zonaid/internal/domain"
	"github.com/aliffatulmf/zonaid/internal/usecase"
	"github.com/aliffatulmf/zonaid/internal/usecase/mocks"
	"github.com/stretchr/testify/assert"
)

func TestDesaUseCase_FetchByKecamatanCode(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mocks.DesaRepositoryMock)
	uc := usecase.NewDesaUseCase(mockRepo)

	expected := []domain.Desa{{ID: 1, Name: "DesaA"}}
	mockRepo.On("FetchByKecamatanCode", ctx, 123).Return(expected, nil)

	result, err := uc.FetchByKecamatanCode(ctx, 123)
	assert.NoError(t, err)
	assert.Equal(t, expected, result)
	mockRepo.AssertExpectations(t)
}
