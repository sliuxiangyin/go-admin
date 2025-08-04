package build

import (
	"fmt"
	"github.com/duke-git/lancet/v2/structs"
	"github.com/duke-git/lancet/v2/strutil"
	"go-vite-tailwind-admin/internal/vender/develop/curd/model"
	"strings"
)

type BuildHandle struct {
	data         model.TemplateData
	fieldsParams []model.CurdFieldsParams

	modelUpdateReq string
	modelCreateReq string
	paramName      string
	columns        []model.FieldColumn
}

func NewBuildHandle(data model.TemplateData, fieldsParams []model.CurdFieldsParams, columns []model.FieldColumn) *BuildHandle {
	/**
	data = map[fileName:admin_roles modelCamelCase:adminRole modelName:AdminRole name:AdminRoles nameCamelCase:adminRoles]
	fieldsParams = [{ColumnComment:ID FieldType: Type:int64 ColumnName:id Validates: Required:<nil> Hidden:<nil>} {ColumnComment:角色名称 FieldType: Type:string ColumnName:name Validates:omitempty,mobile,uniqueDb=admin_users.mobile Required:<nil> Hidden:<nil>} {ColumnComment:创建时间 FieldType: Type:time.Time ColumnName:created_at Validates: Required:<nil> Hidden:<nil>}]
	*/

	return &BuildHandle{
		data:         data,
		fieldsParams: fieldsParams,
		columns:      columns,
	}
}

func (build *BuildHandle) Build() (map[string]any, error) {
	build.modelCreateReq = build.data.Name + "CreateReq"
	build.modelUpdateReq = build.data.Name + "UpdateReq"
	build.paramName = fmt.Sprintf("params.%sParam", build.data.Name)

	toMap, err := structs.New(model.ServiceHandleRes{
		Save:        build.generateSave(),
		Update:      build.generateUpdate(),
		Delete:      build.generateDelete(),
		BatchDelete: build.generateBatchDelete(),
	}).ToMap()
	if err != nil {
		return map[string]any{}, err
	}
	return toMap, nil
}

func (build *BuildHandle) generateSave() string {
	assigns := []string{}
	for _, f := range build.fieldsParams {
		col := strutil.UpperFirst(strutil.CamelCase(f.ColumnName))
		if strings.ToLower(col) == "id" {
			continue
		}
		assigns = append(assigns, fmt.Sprintf("\t\t%s: req.%s,", col, col))
	}
	return fmt.Sprintf(`func (ctr *%sHandler) Save(ctx fiber.Ctx) error {
	var err error
	var req = new(request.%s)
	if err := ctx.Bind().JSON(req); err != nil {
		return response.Error(ctx, "参数解析失败", err)
	}
	errs, vOk := ctr.Validator(ctx, req)
	if vOk {
		return response.Error(ctx, errs, nil)
	}
	err = ctr.%sService.Save(&%s{
%s
	})
	if err != nil {
		return response.Error(ctx, "保存失败", err)
	}
	return response.Ok(ctx, "新增成功", nil)
}`, build.data.Name, build.modelCreateReq, build.data.NameCamelCase, build.paramName, strings.Join(assigns, "\n"))
}

func (build *BuildHandle) generateUpdate() string {
	assigns := []string{}
	for _, f := range build.fieldsParams {
		col := strutil.UpperFirst(strutil.CamelCase(f.ColumnName))
		if strings.ToLower(col) == "id" {
			continue
		}
		assigns = append(assigns, fmt.Sprintf("\t\t%s: req.%s,", col, col))
	}
	return fmt.Sprintf(`func (ctr *%sHandler) Update(ctx fiber.Ctx) error {
	var err error
	var req = new(request.%s)
	idInt, _ := strconv.Atoi(ctx.Params("id"))
	if err = ctx.Bind().JSON(req); err != nil {
		return response.Error(ctx, "参数解析失败", err)
	}
	errs, vOk := ctr.Validator(ctx, req)
	if vOk {
		return response.Error(ctx, errs, nil)
	}
	id := int64(idInt)
	err = ctr.%sService.Update(id, &%s{
		Id: id,
%s
	})
	if err != nil {
		return response.Error(ctx, "更新失败", err)
	}
	return response.Ok(ctx, "更新成功", nil)
}`, build.data.Name, build.modelUpdateReq, build.data.NameCamelCase, build.paramName, strings.Join(assigns, "\n"))
}

func (build *BuildHandle) generateDelete() string {
	return fmt.Sprintf(`func (ctr *%sHandler) Delete(ctx fiber.Ctx) error {
	idStr := ctx.Params("id")
	if idStr == "" {
		return response.Error(ctx, "缺少ID", nil)
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id == 0 {
		return response.Error(ctx, "ID 非法", nil)
	}
	err = ctr.%sService.Delete(id)
	if err != nil {
		return response.Error(ctx, "删除失败: "+err.Error(), nil)
	}
	return response.Ok(ctx, "删除成功", nil)
}`, build.data.Name, build.data.NameCamelCase)
}

func (build *BuildHandle) generateBatchDelete() string {
	return fmt.Sprintf(`func (ctr *%sHandler) BatchDelete(ctx fiber.Ctx) error {
	var payload struct {
		IDs []int64 `+"`json:\"ids\" validate:\"required,min=1,dive,gt=0\"`"+`
	}
	if err := ctx.Bind().Body(&payload); err != nil {
		return response.Error(ctx, "参数解析失败", err)
	}
	if err := validator.New().Struct(payload); err != nil {
		return response.Error(ctx, "参数验证失败", err)
	}
	if err := ctr.%sService.BatchDelete(payload.IDs); err != nil {
		return response.Error(ctx, "批量删除失败", err)
	}
	return response.Ok(ctx, "批量删除成功", nil)
}`, build.data.Name, build.data.NameCamelCase)
}
