package filterHttpHandler

import (
	"github.com/SoySergo/backend/internal/middlewares"
	"github.com/gofiber/fiber/v2"
)

func (h *FilterHandler) SetupFilterRoutes(app *fiber.App, authMiddleware *middlewares.AuthMiddleware) {

	api := app.Group("/api/v1")
	authRoutes := api.Group("/filters", authMiddleware.AuthRequired())
	dAuthRoutes := api.Group("/filter-geometry")

	// Filter CRUD routes
	authRoutes.Post("/", h.CreateFilter)
	authRoutes.Get("/", h.GetUserFilters)
	authRoutes.Get("/last-used", h.GetLastUsedFilter)
	authRoutes.Get("/:id", h.GetFilterByID)
	authRoutes.Put("/:id", h.UpdateFilter)
	authRoutes.Delete("/:id", h.DeleteFilter)
	authRoutes.Patch("/:id/use", h.MarkFilterAsUsed)

	// Geometry routes
	dAuthRoutes.Post("/raw", h.CreateRawGeometry)
	dAuthRoutes.Get("/raw/:id", h.GetRawGeometries)
	dAuthRoutes.Get("/:id", h.GetFilterGeometries)
	authRoutes.Delete("/geometry/:id", h.DeleteFilterGeometry)
}
