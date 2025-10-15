package rest

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aliffatulmf/zonaid/internal/domain"
	"github.com/aliffatulmf/zonaid/internal/rest/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestProvinsiHandler_GetProvinsi_Success(t *testing.T) {
	mockUseCase := new(mocks.ProvinsiUseCaseMock)
	mockProvinsi := []domain.Provinsi{{ID: 1, Code: 11, Name: "Aceh"}}
	mockUseCase.On("Fetch", mock.Anything).Return(mockProvinsi, nil)

	handler := NewProvinsiHandler(mockUseCase)
	req := httptest.NewRequest(http.MethodGet, "/provinsi", nil)
	w := httptest.NewRecorder()

	handler.GetProvinsi(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockUseCase.AssertExpectations(t)
}

func TestProvinsiHandler_GetProvinsi_MethodNotAllowed(t *testing.T) {
	mockUseCase := new(mocks.ProvinsiUseCaseMock)
	handler := NewProvinsiHandler(mockUseCase)
	req := httptest.NewRequest(http.MethodPost, "/provinsi", nil)
	w := httptest.NewRecorder()

	handler.GetProvinsi(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode)
}

func TestProvinsiHandler_GetProvinsi_FetchError(t *testing.T) {
	mockUseCase := new(mocks.ProvinsiUseCaseMock)
	mockUseCase.On("Fetch", mock.Anything).Return([]domain.Provinsi{}, errors.New("db error"))

	handler := NewProvinsiHandler(mockUseCase)
	req := httptest.NewRequest(http.MethodGet, "/provinsi", nil)
	w := httptest.NewRecorder()

	handler.GetProvinsi(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	mockUseCase.AssertExpectations(t)
}
