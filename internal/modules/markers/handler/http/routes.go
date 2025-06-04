package markerHttpHandler

import (
	"github.com/SoySergo/backend/internal/middlewares"
	"github.com/gofiber/fiber/v2"
)

func (h *MarkerHandler) RegisterRoutes(api fiber.Router, authMiddleware *middlewares.AuthMiddleware) {
	markers := api.Group("/markers", authMiddleware.AuthRequired())

	// POST /markers - создать или обновить маркер
	markers.Post("/", h.CreateMarker)

	// PUT /markers/:estate_id - обновить тип маркера
	markers.Put("/:estate_id", h.UpdateMarker)

	// GET /markers/user - получить маркеры текущего пользователя
	markers.Get("/user", h.GetUserMarkers)

	// GET /markers/estates - получить маркеры по ID объектов недвижимости
	markers.Get("/estates", h.GetMarkersByEstates)

	// GET /markers/users - получить маркеры по ID пользователей
	markers.Get("/users", h.GetMarkersByUsers)
}
