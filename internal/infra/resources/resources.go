package resources

import (
	"embed"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"
	"github.com/gofiber/fiber/v3/middleware/static"
	"github.com/gofiber/template/html/v2"
	env "go-vite-tailwind-admin/internal/infra/env"
	"io/fs"
	"net/http"
	"time"
)

const views = "public"
const assets = "public/assets"
const schemas = "public/schemas"

func GetEngine(staticFiles embed.FS) *html.Engine {
	if env.Debug {
		return html.New("./"+views, ".html")
	}
	subFS, err := fs.Sub(staticFiles, views)
	if err != nil {
		log.Fatal(err)
	}
	return html.NewFileSystem(http.FS(subFS), ".html")
}
func GetStatic(staticFiles embed.FS) fiber.Handler {
	if env.Debug {
		return static.New("./"+assets, static.Config{})
	}
	subFS, err := fs.Sub(staticFiles, assets)
	if err != nil {
		log.Fatal(err)
	}
	return static.New("", static.Config{FS: subFS, MaxAge: 0, CacheDuration: time.Second * 0})
}
func GetSchemas(staticFiles embed.FS) fiber.Handler {
	if env.Debug {
		return static.New("./"+schemas, static.Config{})

	}
	subFS, err := fs.Sub(staticFiles, schemas)
	if err != nil {
		log.Fatal(err)
	}
	return static.New("", static.Config{FS: subFS, MaxAge: 0, CacheDuration: time.Second * 0})
}
