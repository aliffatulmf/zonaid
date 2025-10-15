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

func TestKecamatanHandler_GetKecamatanByKotaCode_Success(t *testing.T) {
	mockUseCase := new(mocks.KecamatanUseCaseMock)
	mockKecamatan := []domain.Kecamatan{{ID: 1, Code: 110101, Name: "Baiturrahman", KotaCode: 1101}}
	mockUseCase.On("FetchByKotaCode", mock.Anything, 1101).Return(mockKecamatan, nil)

	handler := NewKecamatanHandler(mockUseCase)
	req := httptest.NewRequest(http.MethodGet, "/kecamatan/1101", nil)
	w := httptest.NewRecorder()

	req.SetPathValue("code", "1101")

	handler.GetKecamatanByKotaCode(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockUseCase.AssertExpectations(t)
}

func TestKecamatanHandler_GetKecamatanByKotaCode_MethodNotAllowed(t *testing.T) {
	mockUseCase := new(mocks.KecamatanUseCaseMock)
	handler := NewKecamatanHandler(mockUseCase)
	req := httptest.NewRequest(http.MethodPost, "/kecamatan/1101", nil)
	w := httptest.NewRecorder()

	req.SetPathValue("code", "1101")

	handler.GetKecamatanByKotaCode(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode)
}

func TestKecamatanHandler_GetKecamatanByKotaCode_InvalidCode(t *testing.T) {
	mockUseCase := new(mocks.KecamatanUseCaseMock)
	handler := NewKecamatanHandler(mockUseCase)
	req := httptest.NewRequest(http.MethodGet, "/kecamatan/abc", nil)
	w := httptest.NewRecorder()

	req.SetPathValue("code", "abc")

	handler.GetKecamatanByKotaCode(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestKecamatanHandler_GetKecamatanByKotaCode_FetchError(t *testing.T) {
	mockUseCase := new(mocks.KecamatanUseCaseMock)
	mockUseCase.On("FetchByKotaCode", mock.Anything, 1101).Return([]domain.Kecamatan{}, errors.New("db error"))

	handler := NewKecamatanHandler(mockUseCase)
	req := httptest.NewRequest(http.MethodGet, "/kecamatan/1101", nil)
	w := httptest.NewRecorder()

	req.SetPathValue("code", "1101")

	handler.GetKecamatanByKotaCode(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	mockUseCase.AssertExpectations(t)
}
