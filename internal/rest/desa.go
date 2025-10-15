package rest

import (
	"context"
	"net/http"
	"strconv"

	"github.com/aliffatulmf/zonaid/internal/domain"
)

type DesaUseCase interface {
	FetchByKecamatanCode(ctx context.Context, code int) ([]domain.Desa, error)
}

type DesaHandler struct {
	useCase DesaUseCase
}

func (h *DesaHandler) GetDesaByKecamatanCode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		ErrMethodNotAllowed(w)
		return
	}

	codeStr := r.PathValue("code")
	code, err := strconv.Atoi(codeStr)
	if err != nil {
		ErrInternalServerError(w, err)
		return
	}

	res, err := h.useCase.FetchByKecamatanCode(r.Context(), code)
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

func NewDesaHandler(useCase DesaUseCase) *DesaHandler {
	return &DesaHandler{
		useCase: useCase,
	}
}
