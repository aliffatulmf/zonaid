package rest

import (
	"context"
	"net/http"
	"strconv"

	"github.com/aliffatulmf/zonaid/internal/domain"
)

type KecamatanUseCase interface {
	FetchByKotaCode(ctx context.Context, code int) ([]domain.Kecamatan, error)
}

type KecamatanHandler struct {
	useCase KecamatanUseCase
}

func (h *KecamatanHandler) GetKecamatanByKotaCode(w http.ResponseWriter, r *http.Request) {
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

	res, err := h.useCase.FetchByKotaCode(r.Context(), code)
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

func NewKecamatanHandler(useCase KecamatanUseCase) *KecamatanHandler {
	return &KecamatanHandler{
		useCase: useCase,
	}
}
