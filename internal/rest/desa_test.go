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

func TestDesaHandler_GetDesaByKecamatanCode_Success(t *testing.T) {
	mockUseCase := new(mocks.DesaUseCaseMock)
	mockDesa := []domain.Desa{{ID: 1, Code: 11010101, Name: "Desa Test", ZipCode: 12345, KecamatanCode: 110101}}
	mockUseCase.On("FetchByKecamatanCode", mock.Anything, 110101).Return(mockDesa, nil)

	handler := NewDesaHandler(mockUseCase)
	req := httptest.NewRequest(http.MethodGet, "/desa/110101", nil)
	w := httptest.NewRecorder()

	req.SetPathValue("code", "110101")

	handler.GetDesaByKecamatanCode(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockUseCase.AssertExpectations(t)
}

func TestDesaHandler_GetDesaByKecamatanCode_MethodNotAllowed(t *testing.T) {
	mockUseCase := new(mocks.DesaUseCaseMock)
	handler := NewDesaHandler(mockUseCase)
	req := httptest.NewRequest(http.MethodPost, "/desa/110101", nil)
	w := httptest.NewRecorder()

	req.SetPathValue("code", "110101")

	handler.GetDesaByKecamatanCode(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode)
}

func TestDesaHandler_GetDesaByKecamatanCode_InvalidCode(t *testing.T) {
	mockUseCase := new(mocks.DesaUseCaseMock)
	handler := NewDesaHandler(mockUseCase)
	req := httptest.NewRequest(http.MethodGet, "/desa/abc", nil)
	w := httptest.NewRecorder()

	req.SetPathValue("code", "abc")

	handler.GetDesaByKecamatanCode(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestDesaHandler_GetDesaByKecamatanCode_FetchError(t *testing.T) {
	mockUseCase := new(mocks.DesaUseCaseMock)
	mockUseCase.On("FetchByKecamatanCode", mock.Anything, 110101).Return([]domain.Desa{}, errors.New("db error"))

	handler := NewDesaHandler(mockUseCase)
	req := httptest.NewRequest(http.MethodGet, "/desa/110101", nil)
	w := httptest.NewRecorder()

	req.SetPathValue("code", "110101")

	handler.GetDesaByKecamatanCode(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	mockUseCase.AssertExpectations(t)
}
