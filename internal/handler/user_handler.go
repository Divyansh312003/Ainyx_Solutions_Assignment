package handler

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"user-age-api/internal/middleware"
	"user-age-api/internal/models"
	"user-age-api/internal/service"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

const maxPageLimit = 100
const maxInt32 = int64(1<<31 - 1)

type UserHandler struct {
	service  service.UserService
	validate *validator.Validate
	log      *zap.Logger
}

func NewUserHandler(userService service.UserService, log *zap.Logger) *UserHandler {
	validate := validator.New()
	_ = validate.RegisterValidation("dob", validateDOB)

	return &UserHandler{
		service:  userService,
		validate: validate,
		log:      log,
	}
}

func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req models.UserRequest
	if err := c.BodyParser(&req); err != nil {
		return h.writeError(c, fiber.StatusBadRequest, "invalid request body", nil)
	}
	normalizeUserRequest(&req)

	if err := h.validate.Struct(req); err != nil {
		return h.writeError(c, fiber.StatusBadRequest, "validation failed", validationDetails(err))
	}

	dob, err := parseDOB(req.DOB)
	if err != nil {
		return h.writeError(c, fiber.StatusBadRequest, "dob must use YYYY-MM-DD format", nil)
	}

	user, err := h.service.CreateUser(c.Context(), service.UserInput{
		Name: req.Name,
		DOB:  dob,
	})
	if err != nil {
		h.log.Error("failed to create user", zap.Error(err), zap.String("requestId", middleware.GetRequestID(c)))
		return h.writeError(c, fiber.StatusInternalServerError, "failed to create user", nil)
	}

	return c.Status(fiber.StatusCreated).JSON(user)
}

func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	id, ok := h.parseID(c)
	if !ok {
		return nil
	}

	user, err := h.service.GetUser(c.Context(), id)
	if service.IsNotFound(err) {
		return h.writeError(c, fiber.StatusNotFound, "user not found", nil)
	}
	if err != nil {
		h.log.Error("failed to get user", zap.Error(err), zap.Int32("userId", id), zap.String("requestId", middleware.GetRequestID(c)))
		return h.writeError(c, fiber.StatusInternalServerError, "failed to get user", nil)
	}

	return c.JSON(user)
}

func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	limit, offset, ok := h.parsePagination(c)
	if !ok {
		return nil
	}

	users, err := h.service.ListUsers(c.Context(), limit, offset)
	if err != nil {
		h.log.Error("failed to list users", zap.Error(err), zap.String("requestId", middleware.GetRequestID(c)))
		return h.writeError(c, fiber.StatusInternalServerError, "failed to list users", nil)
	}

	return c.JSON(users)
}

func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	id, ok := h.parseID(c)
	if !ok {
		return nil
	}

	var req models.UserRequest
	if err := c.BodyParser(&req); err != nil {
		return h.writeError(c, fiber.StatusBadRequest, "invalid request body", nil)
	}
	normalizeUserRequest(&req)

	if err := h.validate.Struct(req); err != nil {
		return h.writeError(c, fiber.StatusBadRequest, "validation failed", validationDetails(err))
	}

	dob, err := parseDOB(req.DOB)
	if err != nil {
		return h.writeError(c, fiber.StatusBadRequest, "dob must use YYYY-MM-DD format", nil)
	}

	user, err := h.service.UpdateUser(c.Context(), id, service.UserInput{
		Name: req.Name,
		DOB:  dob,
	})
	if service.IsNotFound(err) {
		return h.writeError(c, fiber.StatusNotFound, "user not found", nil)
	}
	if err != nil {
		h.log.Error("failed to update user", zap.Error(err), zap.Int32("userId", id), zap.String("requestId", middleware.GetRequestID(c)))
		return h.writeError(c, fiber.StatusInternalServerError, "failed to update user", nil)
	}

	return c.JSON(user)
}

func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	id, ok := h.parseID(c)
	if !ok {
		return nil
	}

	err := h.service.DeleteUser(c.Context(), id)
	if service.IsNotFound(err) {
		return h.writeError(c, fiber.StatusNotFound, "user not found", nil)
	}
	if err != nil {
		h.log.Error("failed to delete user", zap.Error(err), zap.Int32("userId", id), zap.String("requestId", middleware.GetRequestID(c)))
		return h.writeError(c, fiber.StatusInternalServerError, "failed to delete user", nil)
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *UserHandler) parseID(c *fiber.Ctx) (int32, bool) {
	id, err := strconv.ParseInt(c.Params("id"), 10, 32)
	if err != nil || id <= 0 {
		_ = h.writeError(c, fiber.StatusBadRequest, "id must be a positive integer", nil)
		return 0, false
	}
	return int32(id), true
}

func (h *UserHandler) parsePagination(c *fiber.Ctx) (int32, int32, bool) {
	page, ok := parsePositiveQuery(c, "page", 1)
	if !ok {
		_ = h.writeError(c, fiber.StatusBadRequest, "page must be a positive integer", nil)
		return 0, 0, false
	}

	limit, ok := parsePositiveQuery(c, "limit", 50)
	if !ok {
		_ = h.writeError(c, fiber.StatusBadRequest, "limit must be a positive integer", nil)
		return 0, 0, false
	}
	if limit > maxPageLimit {
		_ = h.writeError(c, fiber.StatusBadRequest, "limit cannot exceed 100", nil)
		return 0, 0, false
	}

	offset := int64(page-1) * int64(limit)
	if offset > maxInt32 {
		_ = h.writeError(c, fiber.StatusBadRequest, "page is too large", nil)
		return 0, 0, false
	}

	c.Set("X-Page", strconv.Itoa(page))
	c.Set("X-Limit", strconv.Itoa(limit))

	return int32(limit), int32(offset), true
}

func (h *UserHandler) writeError(c *fiber.Ctx, status int, message string, details interface{}) error {
	return c.Status(status).JSON(models.ErrorResponse{
		Error:     message,
		Details:   details,
		RequestID: middleware.GetRequestID(c),
	})
}

func parsePositiveQuery(c *fiber.Ctx, key string, fallback int) (int, bool) {
	value := c.Query(key)
	if value == "" {
		return fallback, true
	}

	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return 0, false
	}
	return parsed, true
}

func normalizeUserRequest(req *models.UserRequest) {
	req.Name = strings.TrimSpace(req.Name)
	req.DOB = strings.TrimSpace(req.DOB)
}

func parseDOB(value string) (time.Time, error) {
	return time.Parse(models.DateLayout, strings.TrimSpace(value))
}

func validateDOB(fl validator.FieldLevel) bool {
	dob, err := parseDOB(fl.Field().String())
	if err != nil {
		return false
	}

	return !dob.After(time.Now().UTC())
}

func validationDetails(err error) map[string]string {
	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return nil
	}

	details := make(map[string]string, len(validationErrors))
	for _, fieldError := range validationErrors {
		field := strings.ToLower(fieldError.Field())
		switch fieldError.Tag() {
		case "required":
			details[field] = "is required"
		case "min":
			details[field] = "is too short"
		case "max":
			details[field] = "is too long"
		case "dob":
			details[field] = "must be a valid past date in YYYY-MM-DD format"
		default:
			details[field] = "is invalid"
		}
	}

	return details
}
