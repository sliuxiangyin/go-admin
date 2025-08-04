package handlers

import (
	"github.com/gofiber/fiber/v3"
	"go-vite-tailwind-admin/internal/services"
)

type TestHandler struct {
	*AdminBase
	testService *services.TestService
}

func NewTestHandler(router fiber.Router, testService *services.TestService) *TestHandler {
	h := &TestHandler{
		testService: testService,
	}
	router.Get("/", h.Index)
	router.Get("/:id", h.Get)
	router.Post("/", h.Save)
	router.Delete("/:id", h.Delete)
	router.Post("/page", h.Page)
	router.Post("/delete", h.BatchDelete)
	return h
}

func (ctr *TestHandler) Index(ctx fiber.Ctx) error {
	return ctr.testService.Index()
}
func (ctr *TestHandler) Get(ctx fiber.Ctx) error {
	return ctr.testService.Get()
}
func (ctr *TestHandler) Save(ctx fiber.Ctx) error {
	return ctr.testService.Save()
}
func (ctr *TestHandler) Delete(ctx fiber.Ctx) error {
	return ctr.testService.Delete()
}
func (ctr *TestHandler) Page(ctx fiber.Ctx) error {
	return ctr.testService.Page()
}
func (ctr *TestHandler) BatchDelete(ctx fiber.Ctx) error {
	return ctr.testService.BatchDelete()
}
