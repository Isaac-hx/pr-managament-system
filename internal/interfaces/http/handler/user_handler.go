package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"pr-management-system/internal/application"
	"pr-management-system/internal/domain"
	"pr-management-system/internal/interfaces/http/dto"
	"pr-management-system/pkg/response"
	"strconv"

	"github.com/google/uuid"
)

type UserHandler struct {
	UserService application.UserService
	logger      *slog.Logger
}

func NewUserHandler(userService application.UserService, logger *slog.Logger) *UserHandler {
	return &UserHandler{
		UserService: userService,
		logger:      logger,
	}
}

// CreateUser godoc
// @Summary      Create a User
// @Description  Create a new user
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        request body dto.UserRequest true "Create a user request"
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

	userEntity, err := h.UserService.CreateNewUser(r.Context(), cmd)
	if err != nil {
		MapDomainErrorToHTTP(w, h.logger, err)
		return
	}

	res := dto.UserResponse{
		UserID:    userEntity.UserID,
		FullName:  userEntity.FullName,
		Role:      userEntity.RoleStatus,
		CreatedAt: userEntity.CreatedAt,
		UpdatedAt: userEntity.UpdatedAt,
	}

	response.Success(w, http.StatusCreated, "User created successfully", res)
}

// FindUserByID godoc
// @Summary      Find User By ID
// @Description  Find User By ID
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        user_id  path      string  true  "User ID (UUID)"
// @Success      200  {object}  response.Response{data=domain.User}
// @Failure      400  {object}  response.Response
// @Failure      404  {object}  response.Response
// @Failure      500  {object}  response.Response
// @Router       /api/v1/user/{user_id} [get]
func (h *UserHandler) FindByUserID(w http.ResponseWriter, r *http.Request) {
	rawID := r.PathValue("user_id")
	UserID, err := uuid.Parse(rawID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_REQUEST_PARAM", "invalid user_id format", nil)
		return
	}

	userData, err := h.UserService.FindByUserID(r.Context(), UserID)
	if err != nil {
		MapDomainErrorToHTTP(w, h.logger, err)
		return
	}

	response.Success(w, http.StatusOK, "User has found", userData)
}

// FindAllUsers godoc
// @Summary      Find All Users
// @Description  Find All Users
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        page    query     int     false  "Page number"
// @Param        limit   query     int     false  "Number of items per page"
// @Param        order   query     string  false  "Order by field"
// @Param        search  query     string  false  "Search term"
// @Param        role    query     string  false  "Filter by role (approver, requester, reviewer)"
// @Success      200  {object}  response.Response{data=[]domain.User}
// @Failure      400  {object}  response.Response
// @Failure      500  {object}  response.Response
// @Router       /api/v1/user [get]
func (h *UserHandler) FindAllUsers(w http.ResponseWriter, r *http.Request) {
	page := r.URL.Query().Get("page")
	limit := r.URL.Query().Get("limit")
	order := r.URL.Query().Get("order")
	search := r.URL.Query().Get("search")
	role := r.URL.Query().Get("role")

	pageToInt, err := strconv.Atoi(page)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_REQUEST_PARAM", "invalid page format", nil)
		return
	}
	limitToInt, err := strconv.Atoi(limit)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_REQUEST_PARAM", "invalid limit format", nil)
		return
	}

	filter := domain.NewFilter(search, limitToInt, pageToInt, order)
	userFilter := domain.NewUserFilter(filter, domain.Role(role))
	users, err := h.UserService.FindAllUsers(r.Context(), userFilter)
	if err != nil {
		MapDomainErrorToHTTP(w, h.logger, err)
		return
	}
	response.Success(w, http.StatusOK, "Users found successfully", users)
}
