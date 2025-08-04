package middleware

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/duke-git/lancet/v2/strutil"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/skip"
	"github.com/golang-jwt/jwt/v5"
	"go-vite-tailwind-admin/internal/infra/config"
	"go-vite-tailwind-admin/internal/infra/locals"
	"go-vite-tailwind-admin/internal/infra/response"
	"time"
)

func AdminAuth(conf config.Config) fiber.Handler {
	return skip.New(func(c fiber.Ctx) error {
		p := c.Path()
		isSchemas := strutil.HasPrefixAny(p, []string{"/schema"})
		// 执行JWT校验逻辑
		cookie := c.Cookies("auth_token")
		if cookie == "" {
			//return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			//	"code":    fiber.StatusUnauthorized,
			//	"message": "未登录或 Token 缺失",
			//})
			return errorHandler(c, "未登录或 Token 缺失", isSchemas)
		}

		token, err := jwt.ParseWithClaims(cookie, &jwt.MapClaims{}, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("无效的签名方法")
			}
			return []byte(conf.Jwt.SecretKey), nil
		})

		if err != nil {
			//return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			//	"code":    fiber.StatusUnauthorized,
			//	"message": "Token 无效或已过期",
			//	"error":   err.Error(),
			//})
			return errorHandler(c, "Token 无效或已过期", isSchemas)
		}

		if claims, ok := token.Claims.(*jwt.MapClaims); ok && token.Valid {
			if float64(time.Now().Unix()) > (*claims)["exp"].(float64) {
				//return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				//	"code":    fiber.StatusUnauthorized,
				//	"message": "Token 已过期",
				//})
				return errorHandler(c, "Token 已过期", isSchemas)
			}
			c.Locals(locals.Claims, claims)
		}

		return c.Next()
	}, func(c fiber.Ctx) bool {
		// 根据配置文件中的路径列表判断是否跳过校验
		currentPath := c.Path()
		println(currentPath)
		for _, skipPath := range conf.Jwt.SkipJWTPaths {
			if currentPath == skipPath {
				return true // 匹配到跳过路径时跳过校验
			}
		}
		return false // 未匹配到则执行校验
	})
}
func errorHandler(ctx fiber.Ctx, err string, isSchemas bool) error {

	if isSchemas {
		callback := ctx.Query("callback", "jsonpCallback") // 默认回调名
		bytes, _ := json.Marshal(fiber.Map{
			"status": 0,
			"data": fiber.Map{
				"type": "service",
				"dataProvider": fiber.Map{
					"inited": "location.href=\"/admin/login\";",
				},
			},
		})
		content := fmt.Sprintf(
			`%s(%s);`,
			callback,
			string(bytes),
		)
		ctx.Set(fiber.HeaderContentType, fiber.MIMETextJavaScriptCharsetUTF8)
		return ctx.SendString(content)
	}
	if ctx.Path() == "/admin" {

		return ctx.Redirect().To("/admin/login")
	}

	return response.Error(ctx, err, nil)
}
