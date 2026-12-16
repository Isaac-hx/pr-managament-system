package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"pr-management-system/internal/application"
	"pr-management-system/internal/domain"
	"pr-management-system/internal/interfaces/http/dto"
	"pr-management-system/pkg/response"
	"uuid"
)

type UserHandler struct {
	Userservice application.Userservice
	logger      *slog.Logger
}

func NewUserHandler(userService application.Userservice, logger *slog.Logger) *UserHandler {
	return &UserHandler{
		Userservice: userService,
		logger:      logger,
	}
}

// Create Company godoc
// @Summary      Create a User
// @Description  Create a new user
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        request body dto.CompanyRequest true "Create a user request"
// @Success      201  {object}  response.Response{data=dto.UserResponse}
// @Failure      400  {object}  response.Response
// @Failure      409  {object}  response.Response
// @Failure      500  {object}  response.Response
// @Router       /api/v1/user [post]
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req dto.UserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON_BODY", "Request body contains invalid JSON", err.Error())
		return
	}

	_, err := req.Validate()
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_FAILED", err.Error(), nil)
		return
	}

	cmd := application.UserCommand{
		FullName: req.FullName,
		Role:     domain.Role(req.Role),
	}

	userEntity, err := h.Userservice.CreateNewUser(r.Context(), cmd)
	if err != nil {
		MapDomainErrorToHTTP(w, h.logger, err)
		return
	}

	res := dto.UserResponse{
		UserID:    userEntity.UserId,
		FullName:  userEntity.FullName,
		Role:      userEntity.Role,
		CreatedAt: userEntity.CreatedAt,
		UpdatedAt: userEntity.UpdatedAt,
	}

	response.Success(w, http.StatusCreated, "User created successfully", res)
}

// FindCompanyByID godoc
// @Summary      Find Company By ID
// @Description  Find Company By ID
// @Tags         Companies
// @Accept       json
// @Produce      json
// @Param        user_id  path      string  true  "User ID (UUID)"
// @Success      200  {object}  response.Response{data=dto.CompanyResponse}
// @Failure      400  {object}  response.Response
// @Failure      404  {object}  response.Response
// @Failure      500  {object}  response.Response
// @Router       /api/v1/company/{company_id} [get]
func (h *UserHandler) FindByUserID(w http.ResponseWriter, r *http.Request) {
	rawID := r.PathValue("user_id")
	userID, err := uuid.Parse(rawID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_REQUEST_PARAM", "invalid company_id format", nil)
		return
	}

	userData, err := h.Userservice.FindByUserID(r.Context(), userID)
	if err != nil {
		MapDomainErrorToHTTP(w, h.logger, err)
		return
	}

	response.Success(w, http.StatusOK, "Company has found", userData)
}
