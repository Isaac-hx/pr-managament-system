package handler

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"pr-management-system/internal/application"
	"pr-management-system/internal/interfaces/http/dto"
	"pr-management-system/pkg/response"

	"github.com/go-chi/chi/v5"
)

// URLHandler mengelola HTTP request & response untuk resource URL.
type URLHandler struct {
	service *application.URLService
	baseURL string
	logger  *slog.Logger
}

// NewURLHandler membuat instance baru URLHandler.
func NewURLHandler(service *application.URLService, baseURL string, logger *slog.Logger) *URLHandler {
	return &URLHandler{
		service: service,
		baseURL: baseURL,
		logger:  logger,
	}
}

// Shorten godoc
// @Summary      Shorten a long URL
// @Description  Membuat short URL baru dengan opsi custom alias dan waktu kedaluwarsa (TTL)
// @Tags         URLs
// @Accept       json
// @Produce      json
// @Param        request body dto.ShortenURLRequest true "Data URL yang akan dipendekkan"
// @Success      201  {object}  response.Response{data=dto.ShortenURLResponse}
// @Failure      400  {object}  response.Response
// @Failure      409  {object}  response.Response
// @Failure      500  {object}  response.Response
// @Router       /api/v1/shorten [post]
func (h *URLHandler) Shorten(w http.ResponseWriter, r *http.Request) {
	var req dto.ShortenURLRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON_BODY", "Request body contains invalid JSON", err.Error())
		return
	}

	expiresIn, err := req.Validate()
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_FAILED", err.Error(), nil)
		return
	}

	cmd := application.ShortenURLCommand{
		OriginalURL: req.OriginalURL,
		CustomAlias: req.CustomAlias,
		ExpiresIn:   expiresIn,
	}

	urlEntity, err := h.service.ShortenURL(r.Context(), cmd)
	if err != nil {
		MapDomainErrorToHTTP(w, h.logger, err)
		return
	}

	res := dto.ShortenURLResponse{
		ShortCode:   urlEntity.ShortCode,
		OriginalURL: urlEntity.OriginalURL,
		ShortURL:    fmt.Sprintf("%s/%s", h.baseURL, urlEntity.ShortCode),
		ExpiresAt:   urlEntity.ExpiresAt,
		CreatedAt:   urlEntity.CreatedAt,
	}

	response.Success(w, http.StatusCreated, "Short URL created successfully", res)
}

// Redirect godoc
// @Summary      Redirect short URL to original destination
// @Description  Mengarahkan short code ke original URL target menggunakan HTTP 302 Found (dengan Redis Cache-Aside)
// @Tags         Redirect
// @Param        code path string true "Short Code URL"
// @Success      302  {string}  string "Redirected to original URL"
// @Failure      404  {object}  response.Response
// @Failure      410  {object}  response.Response
// @Failure      500  {object}  response.Response
// @Router       /{code} [get]
func (h *URLHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	if code == "" {
		response.Error(w, http.StatusBadRequest, "MISSING_CODE", "Short code is required in URL path", nil)
		return
	}

	originalURL, err := h.service.GetOriginalURL(r.Context(), code)
	if err != nil {
		MapDomainErrorToHTTP(w, h.logger, err)
		return
	}

	// Gunakan HTTP 302 Found (Temporary Redirect) agar browser tetap mengunjungi backend
	// untuk setiap request, sehingga metrik click count dan analitik tetap tercatat akurat.
	http.Redirect(w, r, originalURL, http.StatusFound)
}

// GetStats godoc
// @Summary      Get URL Analytics & Statistics
// @Description  Mengambil statistik URL mencakup jumlah klik, status masa berlaku, dan timestamp pembuatan
// @Tags         URLs
// @Produce      json
// @Param        code path string true "Short Code URL"
// @Success      200  {object}  response.Response{data=dto.URLStatsResponse}
// @Failure      404  {object}  response.Response
// @Failure      500  {object}  response.Response
// @Router       /api/v1/urls/{code}/stats [get]
func (h *URLHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	if code == "" {
		response.Error(w, http.StatusBadRequest, "MISSING_CODE", "Short code is required in URL path", nil)
		return
	}

	urlEntity, err := h.service.GetURLStats(r.Context(), code)
	if err != nil {
		MapDomainErrorToHTTP(w, h.logger, err)
		return
	}

	res := dto.URLStatsResponse{
		ShortCode:   urlEntity.ShortCode,
		OriginalURL: urlEntity.OriginalURL,
		ShortURL:    fmt.Sprintf("%s/%s", h.baseURL, urlEntity.ShortCode),
		ClickCount:  urlEntity.ClickCount,
		IsExpired:   urlEntity.IsExpired(),
		ExpiresAt:   urlEntity.ExpiresAt,
		CreatedAt:   urlEntity.CreatedAt,
		UpdatedAt:   urlEntity.UpdatedAt,
	}

	response.Success(w, http.StatusOK, "URL stats retrieved successfully", res)
}
