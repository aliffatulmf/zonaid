package usecase_test

import (
	"context"
	"testing"

	"github.com/aliffatulmf/zonaid/internal/domain"
	"github.com/aliffatulmf/zonaid/internal/usecase"
	"github.com/aliffatulmf/zonaid/internal/usecase/mocks"
	"github.com/stretchr/testify/assert"
)

func TestKecamatanUseCase_FetchByKotaCode(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mocks.KecamatanRepositoryMock)
	uc := usecase.NewKecamatanUseCase(mockRepo)

	expected := []domain.Kecamatan{{ID: 1, Name: "KecamatanA"}}
	mockRepo.On("FetchByKotaCode", ctx, 456).Return(expected, nil)

	result, err := uc.FetchByKotaCode(ctx, 456)
	assert.NoError(t, err)
	assert.Equal(t, expected, result)
	mockRepo.AssertExpectations(t)
}
