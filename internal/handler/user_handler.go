package handler

import (
	"database/sql"
	"errors"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"github.com/varun/ainyx-backend/internal/logger"
	"github.com/varun/ainyx-backend/internal/models"
	"github.com/varun/ainyx-backend/internal/repository"
	"github.com/varun/ainyx-backend/internal/service"
)

// UserHandler wires HTTP concerns (parsing, status codes, JSON encoding) to the
// service layer. It must never contain business logic.
type UserHandler struct {
	svc      *service.UserService
	validate *validator.Validate
	log      *zap.Logger
}

// NewUserHandler creates a handler with the provided service.
func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{
		svc:      svc,
		validate: validator.New(),
		log:      logger.Get(),
	}
}

// errResponse is the unified error envelope returned on all failure paths.
type errResponse struct {
	Error string `json:"error"`
}

// CreateUser handles POST /users
func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req models.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(errResponse{Error: "invalid JSON body"})
	}
	if err := h.validate.Struct(req); err != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(errResponse{Error: err.Error()})
	}

	resp, err := h.svc.CreateUser(c.Context(), req)
	if err != nil {
		h.log.Error("CreateUser failed", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(errResponse{Error: "internal server error"})
	}
	return c.Status(fiber.StatusCreated).JSON(resp)
}

// GetUser handles GET /users/:id
func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(errResponse{Error: "id must be a positive integer"})
	}

	resp, err := h.svc.GetUserByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) || errors.Is(err, sql.ErrNoRows) {
			return c.Status(fiber.StatusNotFound).JSON(errResponse{Error: "user not found"})
		}
		h.log.Error("GetUser failed", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(errResponse{Error: "internal server error"})
	}
	return c.JSON(resp)
}

// UpdateUser handles PUT /users/:id
func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(errResponse{Error: "id must be a positive integer"})
	}

	var req models.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(errResponse{Error: "invalid JSON body"})
	}
	if err := h.validate.Struct(req); err != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(errResponse{Error: err.Error()})
	}

	resp, err := h.svc.UpdateUser(c.Context(), id, req)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) || errors.Is(err, sql.ErrNoRows) {
			return c.Status(fiber.StatusNotFound).JSON(errResponse{Error: "user not found"})
		}
		h.log.Error("UpdateUser failed", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(errResponse{Error: "internal server error"})
	}
	return c.JSON(resp)
}

// DeleteUser handles DELETE /users/:id
func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(errResponse{Error: "id must be a positive integer"})
	}

	if err := h.svc.DeleteUser(c.Context(), id); err != nil {
		h.log.Error("DeleteUser failed", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(errResponse{Error: "internal server error"})
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// ListUsers handles GET /users with optional ?page=1&page_size=20 query params.
func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)

	users, total, err := h.svc.ListUsers(c.Context(), page, pageSize)
	if err != nil {
		h.log.Error("ListUsers failed", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(errResponse{Error: "internal server error"})
	}

	// Return empty array instead of null when there are no results.
	if users == nil {
		users = []models.UserDetailResponse{}
	}

	return c.JSON(fiber.Map{
		"data":      users,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// parseID extracts and validates the :id path parameter.
func parseID(c *fiber.Ctx) (int64, error) {
	return strconv.ParseInt(c.Params("id"), 10, 64)
}
