package handlers

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"go-vite-tailwind-admin/internal/infra/response"
	"go-vite-tailwind-admin/internal/model/params"
	"go-vite-tailwind-admin/internal/model/request"
	"go-vite-tailwind-admin/internal/services"
	"strconv"
)

type AdminRolesHandler struct {
	*AdminBase
	adminRolesService *services.AdminRolesService
}

func NewAdminRolesHandler(router fiber.Router, adminRolesService *services.AdminRolesService) *AdminRolesHandler {
	h := &AdminRolesHandler{
		adminRolesService: adminRolesService,
	}
	router.Get("/", h.Lists).Name(".lists")
	router.Post("/", h.Save).Name(".save")
	router.Put("/:id", h.Update).Name(".update")
	router.Delete("/:id", h.Delete).Name(".delete")
	router.Post("/delete", h.BatchDelete).Name(".batchDelete")
	return h
}

func (ctr *AdminRolesHandler) Lists(ctx fiber.Ctx) error {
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
	items, count, err := ctr.adminRolesService.Lists(&param)
	if err != nil {
		return response.Error(ctx, "查询总数失败", err)
	}
	return response.Ok(ctx, "ok", fiber.Map{
		"items": items,
		"total": count,
	})
}
func (ctr *AdminRolesHandler) Get(ctx fiber.Ctx) error {
	return ctr.adminRolesService.Get()
}
func (ctr *AdminRolesHandler) Save(ctx fiber.Ctx) error {
	var err error
	var req = new(request.AdminRolesCreateReq)
	if err := ctx.Bind().JSON(req); err != nil {
		return response.Error(ctx, "参数解析失败", err)
	}
	errs, vOk := ctr.Validator(ctx, req)
	if vOk {
		return response.Error(ctx, errs, nil)
	}
	err = ctr.adminRolesService.Save(&params.AdminRolesParam{
		Name:      req.Name,
		CreatedAt: req.CreatedAt,
	})
	if err != nil {
		return response.Error(ctx, "保存失败", err)
	}
	return response.Ok(ctx, "新增成功", nil)
}
func (ctr *AdminRolesHandler) Update(ctx fiber.Ctx) error {
	var err error
	var req = new(request.AdminRolesUpdateReq)
	idInt, _ := strconv.Atoi(ctx.Params("id"))
	if err = ctx.Bind().JSON(req); err != nil {
		return response.Error(ctx, "参数解析失败", err)
	}
	errs, vOk := ctr.Validator(ctx, req)
	if vOk {
		return response.Error(ctx, errs, nil)
	}
	id := int64(idInt)
	err = ctr.adminRolesService.Update(id, &params.AdminRolesParam{
		Id:        id,
		Name:      req.Name,
		CreatedAt: req.CreatedAt,
	})
	if err != nil {
		return response.Error(ctx, "更新失败", err)
	}
	return response.Ok(ctx, "更新成功", nil)
}
func (ctr *AdminRolesHandler) Delete(ctx fiber.Ctx) error {
	idStr := ctx.Params("id")
	if idStr == "" {
		return response.Error(ctx, "缺少ID", nil)
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id == 0 {
		return response.Error(ctx, "ID 非法", nil)
	}
	err = ctr.adminRolesService.Delete(id)
	if err != nil {
		return response.Error(ctx, "删除失败: "+err.Error(), nil)
	}
	return response.Ok(ctx, "删除成功", nil)
}
func (ctr *AdminRolesHandler) BatchDelete(ctx fiber.Ctx) error {
	var payload struct {
		IDs []int64 `json:"ids" validate:"required,min=1,dive,gt=0"`
	}
	if err := ctx.Bind().Body(&payload); err != nil {
		return response.Error(ctx, "参数解析失败", err)
	}
	if err := validator.New().Struct(payload); err != nil {
		return response.Error(ctx, "参数验证失败", err)
	}
	if err := ctr.adminRolesService.BatchDelete(payload.IDs); err != nil {
		return response.Error(ctx, "批量删除失败", err)
	}
	return response.Ok(ctx, "批量删除成功", nil)
}
