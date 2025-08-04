package handlers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"go-vite-tailwind-admin/internal/dal/query"
	"go-vite-tailwind-admin/internal/infra/response"
	"go-vite-tailwind-admin/internal/infra/utils"
	"go-vite-tailwind-admin/internal/model/request"
	"go-vite-tailwind-admin/internal/services"
	"time"
)

type AdminHandler struct {
	*AdminBase
	adminService *services.AdminService
}

func NewAdminHandler(router fiber.Router, adminService *services.AdminService) *AdminHandler {
	h := &AdminHandler{
		adminService: adminService,
	}
	router.Get("", h.Admin)
	router.Get("/login", h.Login)
	router.Post("/login", h.Login)
	router.Get("/logout", h.Logout)
	return h
}
func (h *AdminHandler) Login(ctx fiber.Ctx) error {
	conf := h.Config(ctx)

	if ctx.Method() == fiber.MethodGet {
		return ctx.Render("login", fiber.Map{})
	}

	// 解析登录参数
	var dto = new(request.Login)

	if err := ctx.Bind().JSON(dto); err != nil { // 优化：使用BodyParser替代Bind().JSON
		return response.Error(ctx, "参数解析失败", err)
	}
	errs, vOk := h.Validator(ctx, dto)
	if vOk {
		return response.Error(ctx, errs, nil)
	}
	// 查询用户是否存在
	q := query.Q
	user, err := q.AdminUser.Where(q.AdminUser.Username.Eq(dto.UserName)).First()
	if err != nil {
		return response.Error(ctx, "用户不存在", err)
	}

	// 验证密码（使用utils.PasswordVerify）
	if !utils.PasswordVerify(dto.PassWord, user.Password) {
		return response.Error(ctx, "密码错误", nil)
	}

	// 生成JWT Token（示例使用HS256算法，密钥建议从配置获取）
	claims := jwt.MapClaims{
		"user_id":  user.ID,
		"username": user.Username,
		"exp":      time.Now().Add(time.Second * time.Duration(conf.Jwt.Expire)).Unix(), // 24小时过期
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(conf.Jwt.SecretKey)) // 生产环境应使用安全的密钥
	if err != nil {
		return response.Error(ctx, "Token生成失败", err)
	}

	// 设置Cookie存储Token
	cookie := fiber.Cookie{
		Name:     "auth_token",
		Value:    tokenString,
		Expires:  time.Now().Add(time.Hour * 24),
		Path:     "/",   // 全局有效
		HTTPOnly: true,  // 防止XSS
		Secure:   true,  // 生产环境启用HTTPS时设为true
		SameSite: "Lax", // 防止CSRF
	}
	ctx.Cookie(&cookie)

	return response.Ok(ctx, "登录成功", fiber.Map{
		"user_id":  user.ID,
		"username": user.Username,
	})
}
func (h *AdminHandler) Logout(ctx fiber.Ctx) error {
	// 清除Cookie示例（实际应使JWT失效）
	cookie := fiber.Cookie{
		Name:    "auth_token",
		Value:   "",
		Expires: time.Now().Add(-time.Hour), // 立即过期
		Path:    "/",
	}
	// 需在具体处理函数中使用ctx.Cookie(&cookie)
	ctx.Cookie(&cookie)
	return response.Ok(ctx, "退出成功", nil)
}

func (h *AdminHandler) GetUserInfo() {
	// 后续可添加从Cookie解析JWT获取用户信息的逻辑
}

func (h *AdminHandler) Admin(ctx fiber.Ctx) error {
	if ctx.Method() == fiber.MethodGet {
		return ctx.Render("index", fiber.Map{
			"title": "index",
		})
	}
	return nil
	// 后续可添加从Cookie解析JWT获取用户信息的逻辑
}
