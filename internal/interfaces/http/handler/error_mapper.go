package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"pr-management-system/internal/domain"
	"pr-management-system/pkg/response"
)

// MapDomainErrorToHTTP memetakan error murni Domain bisnis menjadi HTTP status code & payload yang terstruktur.
// Centralized Error Handling mencegah kebocoran detail internal sistem ke publik dan memastikan respon error konsisten.
func MapDomainErrorToHTTP(w http.ResponseWriter, logger *slog.Logger, err error) {
	switch {
	case errors.Is(err, domain.ErrURLNotFound):
		response.Error(w, http.StatusNotFound, "URL_NOT_FOUND", err.Error(), nil)

	case errors.Is(err, domain.ErrURLExpired):
		response.Error(w, http.StatusGone, "URL_EXPIRED", err.Error(), nil)

	case errors.Is(err, domain.ErrAliasAlreadyExists):
		response.Error(w, http.StatusConflict, "ALIAS_ALREADY_EXISTS", err.Error(), nil)

	case errors.Is(err, domain.ErrInvalidURL):
		response.Error(w, http.StatusBadRequest, "INVALID_URL", err.Error(), nil)

	case errors.Is(err, domain.ErrInvalidAlias):
		response.Error(w, http.StatusBadRequest, "INVALID_ALIAS", err.Error(), nil)

	case errors.Is(err, domain.ErrInvalidCompanyName):
		response.Error(w, http.StatusBadRequest, "INVALID_COMPANY_NAME", err.Error(), nil)

	case errors.Is(err, domain.ErrCompanyAlreadyExists):
		response.Error(w, http.StatusConflict, "COMPANY_ALREADY_EXISTS", err.Error(), nil)

	case errors.Is(err, domain.ErrCompanyNotFound):
		response.Error(w, http.StatusNotFound, "COMPANY_NOT_FOUND", err.Error(), nil)

	case errors.Is(err, domain.ErrUserAlreadyExists):
		response.Error(w, http.StatusConflict, "USER_ALREADY_EXISTS", err.Error(), nil)

	case errors.Is(err, domain.ErrUserNotFound):
		response.Error(w, http.StatusNotFound, "USER_NOT_FOUND", err.Error(), nil)

	case errors.Is(err, domain.ErrInvalidCompanyFilter):
		response.Error(w, http.StatusBadRequest, "INVALID_QUERY_PARAMS", err.Error(), nil)

	case errors.Is(err, domain.ErrEmptyBatch):
		response.Error(w, http.StatusBadRequest, "EMPTY_BATCH", err.Error(), nil)

	case errors.Is(err, domain.ErrInvalidQuantity):
		response.Error(w, http.StatusBadRequest, "INVALID_QUANTITY", err.Error(), nil)

	case errors.Is(err, domain.ErrInvalidPrice):
		response.Error(w, http.StatusBadRequest, "INVALID_PRICE", err.Error(), nil)

	case errors.Is(err, domain.ErrInvalidItemName):
		response.Error(w, http.StatusBadRequest, "INVALID_ITEM_NAME", err.Error(), nil)

	case errors.Is(err, domain.ErrInvalidStatusPR):
		response.Error(w, http.StatusBadRequest, "INVALID_STATUS_PR", err.Error(), nil)

	case errors.Is(err, domain.ErrInvalidPRNotFound):
		response.Error(w, http.StatusNotFound, "PR_NOT_FOUND", err.Error(), nil)

	case errors.Is(err, domain.ErrCodeGenerationFailed):
		logger.Error("critical code generation failure", "error", err)
		response.Error(w, http.StatusInternalServerError, "CODE_GEN_FAILED", "Failed to generate short code, please try again", nil)

	default:
		logger.Error("unhandled internal server error", "error", err)
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "An unexpected internal server error occurred", nil)
	}
}
