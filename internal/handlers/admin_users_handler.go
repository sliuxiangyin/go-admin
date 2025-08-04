package handlers

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"go-vite-tailwind-admin/internal/infra/response"
	"go-vite-tailwind-admin/internal/infra/utils"
	"go-vite-tailwind-admin/internal/model/params"
	"go-vite-tailwind-admin/internal/model/request"
	"go-vite-tailwind-admin/internal/services"
	"strconv"
)

type AdminUsersHandler struct {
	*AdminBase
	adminUsersService *services.AdminUsersService
}

func NewAdminUsersHandler(router fiber.Router, adminUsersService *services.AdminUsersService) *AdminUsersHandler {
	h := &AdminUsersHandler{
		adminUsersService: adminUsersService,
	}
	router.Get("/roles", h.GetRoles).Name(".getRoles")
	router.Get("/lists", h.lists).Name(".lists")
	router.Put("/:id", h.Update).Name(".update")
	router.Post("/", h.Save).Name(".save")
	router.Delete("/:id", h.Delete).Name(".delete")
	router.Post("/delete", h.BatchDelete).Name(".batchDelete")
	return h
}

func (ctr *AdminUsersHandler) lists(ctx fiber.Ctx) error {
	///api/sample?orderBy=id&orderDir=asc&page=1&perPage=15
	// 解析分页查询参数（带默认值）
	param := params.ListsParam{
		Page:     1,
		PerPage:  15,
		OrderBy:  "id",
		OrderDir: "desc",
	}

	if ctx.Query("page") != "" {
		param.Page, _ = strconv.Atoi(ctx.Query("page"))
	}

	if ctx.Query("perPage") != "" {
		param.PerPage, _ = strconv.Atoi(ctx.Query("perPage"))
	}
	param.OrderBy = ctx.Query("orderBy", "id")     // 默认按id排序
	param.OrderDir = ctx.Query("orderDir", "desc") // 默认升序
	ctx.Queries()
	items, count, err := ctr.adminUsersService.Index(&param)
	if err != nil {
		return response.Error(ctx, "查询总数失败", err)
	}
	return response.Ok(ctx, "ok", fiber.Map{
		"items": items,
		"total": count,
	})
}
func (ctr *AdminUsersHandler) Save(ctx fiber.Ctx) error {
	// 解析前端提交的新增管理员参数
	var req = new(request.AdminUserCreateReq)
	if err := ctx.Bind().JSON(req); err != nil {
		return response.Error(ctx, "参数解析失败", err)
	}
	errs, vOk := ctr.Validator(ctx, req)
	if vOk {
		return response.Error(ctx, errs, nil)
	}

	hashedPassword, err := utils.PasswordHash(req.Password)
	if err != nil {
		return response.Error(ctx, "密码加密失败", err)
	}
	// 调用 Service 保存
	err = ctr.adminUsersService.Save(&params.AdminUserParam{
		Username: req.Username,
		Password: hashedPassword,
		Email:    req.Email,
		Phone:    req.Phone,
		Avatar:   req.Avatar,
		Status:   req.Status,
		Roles:    req.Roles,
	})
	if err != nil {
		return response.Error(ctx, "保存管理员失败", err)
	}
	return response.Ok(ctx, "新增管理员成功", nil)
}
func (ctr *AdminUsersHandler) Update(ctx fiber.Ctx) error {
	var req = new(request.AdminUserUpdateReq)
	id, _ := strconv.Atoi(ctx.Params("id"))
	if err := ctx.Bind().JSON(req); err != nil {
		return response.Error(ctx, "参数解析失败", err)
	}

	// 校验
	errs, vOk := ctr.Validator(ctx, req)
	if vOk {
		return response.Error(ctx, errs, nil)
	}

	var hashedPassword string
	var err error
	if req.Password != "" {
		hashedPassword, err = utils.PasswordHash(req.Password)
		if err != nil {
			return response.Error(ctx, "密码加密失败", err)
		}
	}

	// 调用 service 更新
	err = ctr.adminUsersService.Update(uint64(id), &params.AdminUserParam{
		Username: req.Username,
		Password: hashedPassword,
		Email:    req.Email,
		Phone:    req.Phone,
		Avatar:   req.Avatar,
		Status:   req.Status,
		Roles:    req.Roles,
	})
	if err != nil {
		return response.Error(ctx, "更新管理员失败", err)
	}

	return response.Ok(ctx, "管理员更新成功", nil)
}
func (ctr *AdminUsersHandler) Delete(ctx fiber.Ctx) error {
	idStr := ctx.Params("id")
	if idStr == "" {
		return response.Error(ctx, "缺少ID", nil)
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id == 0 {
		return response.Error(ctx, " ID 非法", nil)
	}
	err = ctr.adminUsersService.Delete(id)
	if err != nil {
		return response.Error(ctx, "删除失败: "+err.Error(), nil)
	}

	return response.Ok(ctx, "删除成功", nil)
}
func (ctr *AdminUsersHandler) BatchDelete(ctx fiber.Ctx) error {
	var payload struct {
		IDs []int64 `json:"ids" validate:"required,min=1,dive,gt=0"`
	}

	// 解析 JSON 请求体
	if err := ctx.Bind().Body(&payload); err != nil {
		return response.Error(ctx, "参数解析失败", err)
	}

	// 参数验证（使用 validator/v10）
	if err := validator.New().Struct(payload); err != nil {
		return response.Error(ctx, "参数验证失败", err)
	}

	// 执行批量删除
	if err := ctr.adminUsersService.BatchDelete(payload.IDs); err != nil {
		return response.Error(ctx, "批量删除失败", err)
	}

	return response.Ok(ctx, "批量删除成功", nil)
}

// GetRoles 处理获取角色列表的请求
func (ctr *AdminUsersHandler) GetRoles(ctx fiber.Ctx) error {
	roles, err := ctr.adminUsersService.GetRoles()
	if err != nil {
		return response.Error(ctx, "获取角色列表失败", err)
	}
	return response.Ok(ctx, "获取角色成功", roles)
}
