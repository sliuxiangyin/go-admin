package develop

import (
	"github.com/gofiber/fiber/v3"
	"go-vite-tailwind-admin/internal/vender/develop/infra/config"
	"gorm.io/gorm"
)

func Init(route fiber.Router, db *gorm.DB) {
	conf := config.Init()
	genHandler := newTableHandler(db, conf)
	curdHandler := newCurdHandler(db, conf)
	develop := route.Group("/develop", func(ctx fiber.Ctx) error {
		return ctx.Next()
	})
	develop.Get("/tables/get", genHandler.getTables)
	develop.Get("/tables/exist", genHandler.ExistTables)
	develop.Get("/tables/fields", genHandler.GetTablesFields)
	develop.Get("/gen_path/:mold", genHandler.GenPath)
	develop.Post("/generate/:mold", genHandler.Generate)
	develop.Get("/associations/lists", genHandler.Associations)
	develop.Post("/associations/save", genHandler.AssociationsSave)
	develop.Post("/associations/delete", genHandler.AssociationsDelete)
	develop.Get("/curd/columns/:name", curdHandler.getColumns)
	develop.Post("/curd/generate", curdHandler.generate)
}
