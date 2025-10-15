package rest

import (
	"context"
	"net/http"
	"strconv"

	"github.com/aliffatulmf/zonaid/internal/domain"
)

type KotaUseCase interface {
	FetchByProvinsiCode(ctx context.Context, code int) ([]domain.Kota, error)
}

type KotaHandler struct {
	useCase KotaUseCase
}

func (h *KotaHandler) GetKotaByProvinsiCode(w http.ResponseWriter, r *http.Request) {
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

	res, err := h.useCase.FetchByProvinsiCode(r.Context(), code)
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

func NewKotaHandler(useCase KotaUseCase) *KotaHandler {
	return &KotaHandler{
		useCase: useCase,
	}
}
