package internal

import (
	"embed"
	"fmt"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/static"
	"go-vite-tailwind-admin/internal/dal/query"
	"go-vite-tailwind-admin/internal/infra/config"
	"go-vite-tailwind-admin/internal/infra/database"
	env "go-vite-tailwind-admin/internal/infra/env"
	"go-vite-tailwind-admin/internal/infra/resources"
	"go-vite-tailwind-admin/internal/infra/validate"
	"go-vite-tailwind-admin/internal/routes"
	"log"
)

func Boot(staticFiles embed.FS) {
	fmt.Printf("is debug:%v", env.Debug)
	conf := config.Init()
	db := database.Init(conf.Database)

	va := validate.Init(db)
	tmpl := resources.GetEngine(staticFiles)
	app := fiber.New(fiber.Config{
		Views:         tmpl,
		CaseSensitive: true,
		StrictRouting: false, // <- 关闭严格路由
		ServerHeader:  "Fiber",
		AppName:       "Test App v1.0.1",
		ErrorHandler: func(ctx fiber.Ctx, err error) error {
			log.Println("[Fiber Error]", err)
			return ctx.Status(500).SendString("Internal Server Error")
		},
	})
	app.Use("assets/*", resources.GetStatic(staticFiles))
	app.Use("uploads/*", static.New("./uploads", static.Config{}))
	query.SetDefault(db)

	routes.Admin(app, staticFiles, tmpl, conf, db, va)
	// Start the server on port 3000
	log.Fatal(app.Listen(":3000"))
}
