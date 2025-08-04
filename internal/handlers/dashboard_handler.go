package handlers

import (
	"github.com/gofiber/fiber/v3"
	"go-vite-tailwind-admin/internal/services"
)

type DashboardHandler struct {
	*AdminBase
	dashboardService *services.DashboardService
}

func NewDashboardHandler(router fiber.Router, dashboardService *services.DashboardService) *DashboardHandler {
	h := &DashboardHandler{
		dashboardService: dashboardService,
	}
	router.Get("/", h.Index)
	return h
}

func (ctr *DashboardHandler) Index(ctx fiber.Ctx) error {
	if ctx.Method() == fiber.MethodGet {
		return ctx.SendFile("public/schemas/login.js")
	}
	return nil
}
