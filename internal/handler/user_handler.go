package handler

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/yourusername/age-calculator/internal/logger"
	"github.com/yourusername/age-calculator/internal/models"
	"github.com/yourusername/age-calculator/internal/repository"
	"github.com/yourusername/age-calculator/internal/service"
	"go.uber.org/zap"
)

// UserHandler handles user-related HTTP requests
type UserHandler struct {
	userService service.UserService
	validate    *validator.Validate
}

// NewUserHandler creates a new user handler
func NewUserHandler(userService service.UserService, validate *validator.Validate) *UserHandler {
	return &UserHandler{
		userService: userService,
		validate:    validate,
	}
}

// CreateUser handles POST /users
func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	requestID := c.Locals("requestId").(string)

	req := &models.CreateUserRequest{}
	if err := c.BodyParser(req); err != nil {
		logger.Warn("invalid request body",
			zap.String("requestId", requestID),
			zap.Error(err),
		)
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Code:    "INVALID_REQUEST",
			Message: "Invalid request body",
		})
	}

	// Validate request
	if err := h.validate.Struct(req); err != nil {
		logger.Warn("validation error",
			zap.String("requestId", requestID),
			zap.Error(err),
		)
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Code:    "VALIDATION_ERROR",
			Message: fmt.Sprintf("Validation failed: %v", err),
		})
	}

	user, err := h.userService.CreateUser(c.Context(), req.Name, req.DOB)
	if err != nil {
		logger.Error("failed to create user",
			zap.String("requestId", requestID),
			zap.Error(err),
		)
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to create user",
		})
	}

	logger.Info("user created",
		zap.String("requestId", requestID),
		zap.Int("userId", user.ID),
	)

	return c.Status(fiber.StatusCreated).JSON(models.NewUserResponse(user, false))
}

// GetUser handles GET /users/:id
func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	requestID := c.Locals("requestId").(string)

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		logger.Warn("invalid user id",
			zap.String("requestId", requestID),
			zap.String("id", c.Params("id")),
		)
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Code:    "INVALID_ID",
			Message: "Invalid user ID",
		})
	}

	user, err := h.userService.GetUser(c.Context(), id)
	if err != nil {
		status := fiber.StatusInternalServerError
		code := "INTERNAL_ERROR"
		message := "Failed to get user"
		if errors.Is(err, repository.ErrUserNotFound) {
			status = fiber.StatusNotFound
			code = "NOT_FOUND"
			message = "User not found"
		}

		logger.Warn("user not found",
			zap.String("requestId", requestID),
			zap.Int("userId", id),
			zap.Error(err),
		)
		return c.Status(status).JSON(models.ErrorResponse{
			Code:    code,
			Message: message,
		})
	}

	logger.Info("user retrieved",
		zap.String("requestId", requestID),
		zap.Int("userId", id),
	)

	return c.Status(fiber.StatusOK).JSON(models.NewUserResponse(user, true))
}

// GetAllUsers handles GET /users
func (h *UserHandler) GetAllUsers(c *fiber.Ctx) error {
	requestID := c.Locals("requestId").(string)

	// Check for pagination params
	limitStr := c.Query("limit", "")
	offsetStr := c.Query("offset", "")

	var users []*models.User
	var err error

	if limitStr != "" && offsetStr != "" {
		limit, err := strconv.Atoi(limitStr)
		if err != nil {
			logger.Warn("invalid limit parameter",
				zap.String("requestId", requestID),
				zap.String("limit", limitStr),
			)
			return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
				Code:    "INVALID_LIMIT",
				Message: "Invalid limit parameter",
			})
		}

		offset, err := strconv.Atoi(offsetStr)
		if err != nil {
			logger.Warn("invalid offset parameter",
				zap.String("requestId", requestID),
				zap.String("offset", offsetStr),
			)
			return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
				Code:    "INVALID_OFFSET",
				Message: "Invalid offset parameter",
			})
		}

		if limit <= 0 || limit > 100 {
			limit = 10
		}
		if offset < 0 {
			offset = 0
		}

		users, err = h.userService.GetAllUsersPaginated(c.Context(), limit, offset)
	} else {
		users, err = h.userService.GetAllUsers(c.Context())
	}

	if err != nil {
		logger.Error("failed to get users",
			zap.String("requestId", requestID),
			zap.Error(err),
		)
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to get users",
		})
	}

	logger.Info("users retrieved",
		zap.String("requestId", requestID),
		zap.Int("count", len(users)),
	)

	return c.Status(fiber.StatusOK).JSON(models.NewUserResponses(users, true))
}

// UpdateUser handles PUT /users/:id
func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	requestID := c.Locals("requestId").(string)

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		logger.Warn("invalid user id",
			zap.String("requestId", requestID),
			zap.String("id", c.Params("id")),
		)
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Code:    "INVALID_ID",
			Message: "Invalid user ID",
		})
	}

	req := &models.UpdateUserRequest{}
	if err := c.BodyParser(req); err != nil {
		logger.Warn("invalid request body",
			zap.String("requestId", requestID),
			zap.Error(err),
		)
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Code:    "INVALID_REQUEST",
			Message: "Invalid request body",
		})
	}

	// Validate request
	if err := h.validate.Struct(req); err != nil {
		logger.Warn("validation error",
			zap.String("requestId", requestID),
			zap.Error(err),
		)
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Code:    "VALIDATION_ERROR",
			Message: fmt.Sprintf("Validation failed: %v", err),
		})
	}

	user, err := h.userService.UpdateUser(c.Context(), id, req.Name, req.DOB)
	if err != nil {
		status := fiber.StatusInternalServerError
		code := "INTERNAL_ERROR"
		message := "Failed to update user"
		if errors.Is(err, repository.ErrUserNotFound) {
			status = fiber.StatusNotFound
			code = "NOT_FOUND"
			message = "User not found"
		}

		logger.Error("failed to update user",
			zap.String("requestId", requestID),
			zap.Int("userId", id),
			zap.Error(err),
		)
		return c.Status(status).JSON(models.ErrorResponse{
			Code:    code,
			Message: message,
		})
	}

	logger.Info("user updated",
		zap.String("requestId", requestID),
		zap.Int("userId", id),
	)

	return c.Status(fiber.StatusOK).JSON(models.NewUserResponse(user, false))
}

// DeleteUser handles DELETE /users/:id
func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	requestID := c.Locals("requestId").(string)

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		logger.Warn("invalid user id",
			zap.String("requestId", requestID),
			zap.String("id", c.Params("id")),
		)
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Code:    "INVALID_ID",
			Message: "Invalid user ID",
		})
	}

	err = h.userService.DeleteUser(c.Context(), id)
	if err != nil {
		status := fiber.StatusInternalServerError
		code := "INTERNAL_ERROR"
		message := "Failed to delete user"
		if errors.Is(err, repository.ErrUserNotFound) {
			status = fiber.StatusNotFound
			code = "NOT_FOUND"
			message = "User not found"
		}

		logger.Error("failed to delete user",
			zap.String("requestId", requestID),
			zap.Int("userId", id),
			zap.Error(err),
		)
		return c.Status(status).JSON(models.ErrorResponse{
			Code:    code,
			Message: message,
		})
	}

	logger.Info("user deleted",
		zap.String("requestId", requestID),
		zap.Int("userId", id),
	)

	return c.SendStatus(fiber.StatusNoContent)
}
