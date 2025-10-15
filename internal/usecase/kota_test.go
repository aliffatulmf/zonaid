package usecase_test

import (
	"context"
	"testing"

	"github.com/aliffatulmf/zonaid/internal/domain"
	"github.com/aliffatulmf/zonaid/internal/usecase"
	"github.com/aliffatulmf/zonaid/internal/usecase/mocks"
	"github.com/stretchr/testify/assert"
)

func TestKotaUseCase_FetchByProvinsiCode(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mocks.KotaRepositoryMock)
	uc := usecase.NewKotaUseCase(mockRepo)

	expected := []domain.Kota{{ID: 1, Name: "KotaA"}}
	mockRepo.On("FetchByProvinsiCode", ctx, 789).Return(expected, nil)

	result, err := uc.FetchByProvinsiCode(ctx, 789)
	assert.NoError(t, err)
	assert.Equal(t, expected, result)
	mockRepo.AssertExpectations(t)
}
