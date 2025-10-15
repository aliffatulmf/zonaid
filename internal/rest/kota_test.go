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

func TestKotaHandler_GetKotaByProvinsiCode_Success(t *testing.T) {
	mockUseCase := new(mocks.KotaUseCaseMock)
	mockKota := []domain.Kota{{ID: 1, Code: 1101, Name: "Banda Aceh", ProvinsiCode: 11}}
	mockUseCase.On("FetchByProvinsiCode", mock.Anything, 11).Return(mockKota, nil)

	handler := NewKotaHandler(mockUseCase)
	req := httptest.NewRequest(http.MethodGet, "/kota/11", nil)
	w := httptest.NewRecorder()

	// Simulate chi's PathValue
	req.SetPathValue("code", "11")

	handler.GetKotaByProvinsiCode(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockUseCase.AssertExpectations(t)
}

func TestKotaHandler_GetKotaByProvinsiCode_MethodNotAllowed(t *testing.T) {
	mockUseCase := new(mocks.KotaUseCaseMock)
	handler := NewKotaHandler(mockUseCase)
	req := httptest.NewRequest(http.MethodPost, "/kota/11", nil)
	w := httptest.NewRecorder()

	req.SetPathValue("code", "11")

	handler.GetKotaByProvinsiCode(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode)
}

func TestKotaHandler_GetKotaByProvinsiCode_InvalidCode(t *testing.T) {
	mockUseCase := new(mocks.KotaUseCaseMock)
	handler := NewKotaHandler(mockUseCase)
	req := httptest.NewRequest(http.MethodGet, "/kota/abc", nil)
	w := httptest.NewRecorder()

	req.SetPathValue("code", "abc")

	handler.GetKotaByProvinsiCode(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestKotaHandler_GetKotaByProvinsiCode_FetchError(t *testing.T) {
	mockUseCase := new(mocks.KotaUseCaseMock)
	mockUseCase.On("FetchByProvinsiCode", mock.Anything, 11).Return([]domain.Kota{}, errors.New("db error"))

	handler := NewKotaHandler(mockUseCase)
	req := httptest.NewRequest(http.MethodGet, "/kota/11", nil)
	w := httptest.NewRecorder()

	req.SetPathValue("code", "11")

	handler.GetKotaByProvinsiCode(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	mockUseCase.AssertExpectations(t)
}
