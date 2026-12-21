package users

import (
	"log/slog"

	"github.com/gofiber/fiber/v2"

	"badr/internal/adapters/in/http/responses"
)

// ListUsers handles GET /v1/users.
func (h *Handler) ListUsers(c *fiber.Ctx) error {
	users, err := h.listUsersUsecase.Execute(c.UserContext())
	if err != nil {
		slog.Error("list users failed", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(responses.ErrorResponse{Error: "internal server error"})
	}

	body := responses.ListUsersResponse{Users: make([]responses.UserResponse, 0, len(users))}
	for _, u := range users {
		body.Users = append(body.Users, responses.UserResponse{Name: u.DisplayName()})
	}
	return c.JSON(body)
}
