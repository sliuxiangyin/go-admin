package routes

import (
	"embed"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/template/html/v2"
	"go-vite-tailwind-admin/internal/handlers"
	"go-vite-tailwind-admin/internal/infra/config"
	"go-vite-tailwind-admin/internal/infra/locals"
	"go-vite-tailwind-admin/internal/infra/permission"
	"go-vite-tailwind-admin/internal/infra/resources"
	"go-vite-tailwind-admin/internal/routes/middleware"
	"go-vite-tailwind-admin/internal/services"
	"go-vite-tailwind-admin/internal/vender/develop"
	"gorm.io/gorm"
)

func Admin(app *fiber.App, staticFiles embed.FS, tmpl *html.Engine, conf config.Config, db *gorm.DB, validator *validator.Validate) {

	permission.Init(db)

	adminRoute := app.Group("/"+conf.Server.BackendAddress, func(ctx fiber.Ctx) error {
		ctx.Locals(locals.Templates, tmpl.Templates)
		ctx.Locals(locals.Conf, conf)
		ctx.Locals(locals.Db, db)
		ctx.Locals(locals.Validator, validator)
		ctx.Locals(locals.App, app)
		return ctx.Next()
	})

	app.Use(middleware.AdminAuth(conf))
	app.Use("schemas/*", resources.GetSchemas(staticFiles))

	// --- auto:register:start ---
handlers.NewAdminHandler(adminRoute, services.NewAdminService())
	handlers.NewDashboardHandler(adminRoute.Group("/dashboard").Name("dashboard"), services.NewDashboardService())
	handlers.NewAdminUsersHandler(adminRoute.Group("/adminusers").Name("adminusers"), services.NewAdminUsersService())
	handlers.NewUploadHandler(adminRoute.Group("/upload").Name("upload"), services.NewUploadService())
	handlers.NewAdminRolesHandler(adminRoute.Group("/adminRoles").Name("adminRoles"), services.NewAdminRolesService())
	handlers.NewAdminMenusHandler(adminRoute.Group("/adminMenus").Name("adminMenus"), services.NewAdminMenusService())
// --- auto:register:end ---
	develop.Init(adminRoute, db)

}
