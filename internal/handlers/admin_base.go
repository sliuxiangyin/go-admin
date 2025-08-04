package handlers

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"go-vite-tailwind-admin/internal/infra/config"
	"go-vite-tailwind-admin/internal/infra/locals"
	"go-vite-tailwind-admin/internal/infra/validate"
)

type AdminBase struct {
}

func (b *AdminBase) Config(ctx fiber.Ctx) config.Config {
	if cfg, ok := locals.Get[config.Config](ctx, locals.Conf); ok {
		return cfg
	}
	panic("Config not found in ctx.Locals")
}
func (b *AdminBase) Validator(ctx fiber.Ctx, data interface{}) (string, bool) {
	if va, ok := locals.Get[*validator.Validate](ctx, locals.Validator); ok {
		if err := va.Struct(data); err != nil {
			return validate.TranslateError(err), true
		}
	}
	return "", false
}
