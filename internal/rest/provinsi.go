package rest

import (
	"context"
	"net/http"

	"github.com/aliffatulmf/zonaid/internal/domain"
)

type ProvinsiUseCase interface {
	Fetch(ctx context.Context) ([]domain.Provinsi, error)
}

type ProvinsiHandler struct {
	useCase ProvinsiUseCase
}

func (h *ProvinsiHandler) GetProvinsi(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		ErrMethodNotAllowed(w)
		return
	}

	res, err := h.useCase.Fetch(r.Context())
	if err != nil {
		ErrInternalServerError(w, err)
		return
	}

	err = RespondJSON(w, http.StatusOK, res)
	if err != nil {
		ErrInternalServerError(w, err)
		return
	}
}

func NewProvinsiHandler(useCase ProvinsiUseCase) *ProvinsiHandler {
	return &ProvinsiHandler{
		useCase: useCase,
	}
}
