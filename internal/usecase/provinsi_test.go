package usecase_test

import (
	"context"
	"testing"

	"github.com/aliffatulmf/zonaid/internal/domain"
	"github.com/aliffatulmf/zonaid/internal/usecase"
	"github.com/aliffatulmf/zonaid/internal/usecase/mocks"
	"github.com/stretchr/testify/assert"
)

func TestProvinceUseCase_Fetch(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mocks.ProvinsiRepositoryMock)
	uc := usecase.NewProvinceUseCase(mockRepo)

	expected := []domain.Provinsi{{ID: 1, Name: "ProvinsiA"}}
	mockRepo.On("Fetch", ctx).Return(expected, nil)

	result, err := uc.Fetch(ctx)
	assert.NoError(t, err)
	assert.Equal(t, expected, result)
	mockRepo.AssertExpectations(t)
}
