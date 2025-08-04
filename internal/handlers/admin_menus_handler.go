package handlers

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"go-vite-tailwind-admin/internal/infra/locals"
	"go-vite-tailwind-admin/internal/infra/response"
	"go-vite-tailwind-admin/internal/model/params"
	"go-vite-tailwind-admin/internal/model/request"
	"go-vite-tailwind-admin/internal/services"
	"strconv"
)

type AdminMenusHandler struct {
	*AdminBase
	adminMenusService *services.AdminMenusService
}

func NewAdminMenusHandler(router fiber.Router, adminMenusService *services.AdminMenusService) *AdminMenusHandler {
	h := &AdminMenusHandler{
		adminMenusService: adminMenusService,
	}
	router.Get("/lists", h.Lists).Name(".lists")
	router.Get("/options", h.Options).Name(".options") // 已有路由，完善实现
	router.Get("/getRoutes", h.GetRoutes).Name(".getRoutes")
	router.Post("/", h.Save).Name(".save")
	router.Put("/:id", h.Update).Name(".update")
	router.Delete("/:id", h.Delete).Name(".delete")
	router.Post("/delete", h.BatchDelete).Name(".batchDelete")

	return h
}

func (ctr *AdminMenusHandler) Lists(ctx fiber.Ctx) error {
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
	items, count, err := ctr.adminMenusService.Lists(&param)
	if err != nil {
		return response.Error(ctx, "查询总数失败", err)
	}
	return response.Ok(ctx, "ok", fiber.Map{
		"items": items,
		"total": count,
	})
}

// Options 返回amis select需要的菜单选项（支持搜索）
func (ctr *AdminMenusHandler) Options(ctx fiber.Ctx) error {
	// 解析搜索关键词（前端通过q参数传递）
	keyword := ctx.Query("q")
	// 调用Service获取匹配的菜单选项
	options, err := ctr.adminMenusService.Options(keyword)
	if err != nil {
		return response.Error(ctx, "获取菜单选项失败", err)
	}
	// 返回格式：[{label: "菜单名称", value: 菜单ID}, ...]
	return response.Ok(ctx, "获取成功", options)
}
func (ctr *AdminMenusHandler) Save(ctx fiber.Ctx) error {
	var err error
	var req = new(request.AdminMenusCreateReq)
	if err := ctx.Bind().JSON(req); err != nil {
		return response.Error(ctx, "参数解析失败", err)
	}
	errs, vOk := ctr.Validator(ctx, req)
	if vOk {
		return response.Error(ctx, errs, nil)
	}
	err = ctr.adminMenusService.Save(&params.AdminMenusParam{
		ParentId:  req.ParentId,
		Name:      req.Name,
		Type:      req.Type,
		Path:      req.Path,
		Component: req.Component,
		Redirect:  req.Redirect,
		RouteName: req.RouteName,
		Icon:      req.Icon,
		OrderNum:  req.OrderNum,
		Visible:   req.Visible,
		ApiUrl:    req.ApiUrl,
		Method:    req.Method,
		Status:    req.Status,
	})
	if err != nil {
		return response.Error(ctx, "保存失败", err)
	}
	return response.Ok(ctx, "新增成功", nil)
}
func (ctr *AdminMenusHandler) Update(ctx fiber.Ctx) error {
	var err error
	var req = new(request.AdminMenusUpdateReq)
	idInt, _ := strconv.Atoi(ctx.Params("id"))
	if err = ctx.Bind().JSON(req); err != nil {
		return response.Error(ctx, "参数解析失败", err)
	}
	errs, vOk := ctr.Validator(ctx, req)
	if vOk {
		return response.Error(ctx, errs, nil)
	}
	id := int64(idInt)
	err = ctr.adminMenusService.Update(id, &params.AdminMenusParam{
		Id:        id,
		ParentId:  req.ParentId,
		Name:      req.Name,
		Type:      req.Type,
		Path:      req.Path,
		Component: req.Component,
		Redirect:  req.Redirect,
		RouteName: req.RouteName,
		Icon:      req.Icon,
		OrderNum:  req.OrderNum,
		Visible:   req.Visible,
		ApiUrl:    req.ApiUrl,
		Method:    req.Method,
		Status:    req.Status,
	})
	if err != nil {
		return response.Error(ctx, "更新失败", err)
	}
	return response.Ok(ctx, "更新成功", nil)
}
func (ctr *AdminMenusHandler) Delete(ctx fiber.Ctx) error {
	idStr := ctx.Params("id")
	if idStr == "" {
		return response.Error(ctx, "缺少ID", nil)
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id == 0 {
		return response.Error(ctx, "ID 非法", nil)
	}
	err = ctr.adminMenusService.Delete(id)
	if err != nil {
		return response.Error(ctx, "删除失败: "+err.Error(), nil)
	}
	return response.Ok(ctx, "删除成功", nil)
}
func (ctr *AdminMenusHandler) BatchDelete(ctx fiber.Ctx) error {
	var payload struct {
		IDs []int64 `json:"ids" validate:"required,min=1,dive,gt=0"`
	}
	if err := ctx.Bind().Body(&payload); err != nil {
		return response.Error(ctx, "参数解析失败", err)
	}
	if err := validator.New().Struct(payload); err != nil {
		return response.Error(ctx, "参数验证失败", err)
	}
	if err := ctr.adminMenusService.BatchDelete(payload.IDs); err != nil {
		return response.Error(ctx, "批量删除失败", err)
	}
	return response.Ok(ctx, "批量删除成功", nil)
}
func (ctr *AdminMenusHandler) GetRoutes(ctx fiber.Ctx) error {
	var app *fiber.App
	var ok bool
	if app, ok = locals.Get[*fiber.App](ctx, locals.App); !ok {
		return response.Error(ctx, "获取失败", nil)
	}
	var routes []fiber.Route

	for _, route := range app.GetRoutes() {
		if route.Name == "" {
			continue
		}
		routes = append(routes, route)
	}

	return response.Ok(ctx, "批量删除成功", routes)
}
