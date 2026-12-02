package user

import (
	"github.com/gin-gonic/gin"
	"github.com/yourorg/my-app/internal/platform/httpx"

	apperrors "github.com/yourorg/my-app/pkg/errors"
	"github.com/yourorg/my-app/pkg/response"
)

// Handler serves HTTP requests for users.
type Handler struct {
	service Service
}

// NewHandler creates a new user Handler.
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// Create godoc
//
//	@Summary		Create a user
//	@Description	Creates a new user.
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		CreateUserRequest	true	"User payload"
//	@Success		201		{object}	response.Envelope{data=UserResponse}
//	@Failure		400		{object}	response.Envelope
//	@Failure		401		{object}	response.Envelope
//	@Failure		409		{object}	response.Envelope
//	@Router			/users [post]
func (h *Handler) CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := httpx.BindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}

	user, err := h.service.CreateUser(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "user created successfully", user)
}

// Get godoc
//
//	@Summary		Get a user
//	@Description	Returns a single user by ID.
//	@Tags			users
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		string	true	"User ID"
//	@Success		200	{object}	response.Envelope{data=UserResponse}
//	@Failure		401	{object}	response.Envelope
//	@Failure		404	{object}	response.Envelope
//	@Router			/users/{id} [get]
func (h *Handler) GetUserByID(c *gin.Context) {
	user, err := h.service.GetUserByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "user retrieved successfully", user)
}

// Update godoc
//
//	@Summary		Update a user
//	@Description	Partially updates a user.
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		string				true	"User ID"
//	@Param			request	body		UpdateUserRequest	true	"Fields to update"
//	@Success		200		{object}	response.Envelope{data=UserResponse}
//	@Failure		400		{object}	response.Envelope
//	@Failure		401		{object}	response.Envelope
//	@Failure		404		{object}	response.Envelope
//	@Failure		409		{object}	response.Envelope
//	@Router			/users/{id} [patch]
func (h *Handler) UpdateUser(c *gin.Context) {
	var req UpdateUserRequest
	if err := httpx.BindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}

	user, err := h.service.UpdateUser(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "user updated successfully", user)
}

// Delete godoc
//
//	@Summary		Delete a user
//	@Description	Soft-deletes a user by ID.
//	@Tags			users
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		string	true	"User ID"
//	@Success		200	{object}	response.Envelope
//	@Failure		401	{object}	response.Envelope
//	@Failure		404	{object}	response.Envelope
//	@Router			/users/{id} [delete]
func (h *Handler) DeleteUser(c *gin.Context) {
	if err := h.service.DeleteUser(c.Request.Context(), c.Param("id")); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContentSuccess(c, "user deleted successfully")
}

// List godoc
//
//	@Summary		List users
//	@Description	Returns a paginated list of users.
//	@Tags			users
//	@Produce		json
//	@Security		BearerAuth
//	@Param			page		query		int		false	"Page number"		default(1)
//	@Param			limit		query		int		false	"Items per page"	default(20)
//	@Param			search		query		string	false	"Search term"
//	@Param			sort_by		query		string	false	"Sort column (name, email, created_at)"
//	@Param			sort_dir	query		string	false	"Sort direction (asc, desc)"
//	@Success		200			{object}	response.Envelope{data=UserListResponse}
//	@Failure		401			{object}	response.Envelope
//	@Router			/users [get]
func (h *Handler) ListUsers(c *gin.Context) {
	var req ListUsersRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Error(c, apperrors.NewBadRequestError("invalid query parameters"))
		return
	}

	result, err := h.service.ListUsers(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "users retrieved successfully", result)
}
