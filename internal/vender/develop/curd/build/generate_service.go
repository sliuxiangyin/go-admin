package build

import (
	"fmt"
	"github.com/duke-git/lancet/v2/slice"
	"github.com/duke-git/lancet/v2/structs"
	"github.com/duke-git/lancet/v2/strutil"
	"go-vite-tailwind-admin/internal/vender/develop/curd/model"
	"strings"
)

type BuildService struct {
	data         model.TemplateData
	fieldsParams []model.CurdFieldsParams
	columns      []model.FieldColumn
}

func NewBuildService(data model.TemplateData, fieldsParams []model.CurdFieldsParams, columns []model.FieldColumn) *BuildService {
	return &BuildService{
		data,
		fieldsParams,
		columns,
	}
}
func (build *BuildService) Build() (map[string]any, error) {
	/**
	data = map[fileName:admin_roles modelCamelCase:adminRole modelName:AdminRole name:AdminRoles nameCamelCase:adminRoles]
	fieldsParams = [{ColumnComment:ID FieldType: Type:int64 ColumnName:id Validates: Required:<nil> Hidden:<nil>} {ColumnComment:角色名称 FieldType: Type:string ColumnName:name Validates:omitempty,mobile,uniqueDb=admin_users.mobile Required:<nil> Hidden:<nil>} {ColumnComment:创建时间 FieldType: Type:time.Time ColumnName:created_at Validates: Required:<nil> Hidden:<nil>}]
	*/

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

func (build *BuildService) generateSave() string {
	// 构造结构体赋值
	var assigns []string
	for _, f := range build.fieldsParams {
		val := strutil.UpperFirst(strutil.CamelCase(f.ColumnName))
		if strings.ToLower(f.ColumnName) == "id" || strings.ToLower(f.ColumnName) == "created_at" || strings.ToLower(f.ColumnName) == "updated_at" {
			continue
		}
		column, ok := slice.FindBy(build.columns, func(i int, item model.FieldColumn) bool {
			return item.ColumnName == f.ColumnName
		})
		if !ok {
			continue
		}

		if f.Type == "time.Time" {
			assigns = append(assigns, fmt.Sprintf("\t\t%s: time.Now(),", column.Name))
		} else {
			assigns = append(assigns, fmt.Sprintf("\t\t%s: p.%s,", column.Name, val))
		}

	}

	return fmt.Sprintf(`func (ser *%sService) Save(p *params.%sParam) error {
	data := &model.%s{
%s
	}
	if err := query.Q.%s.Create(data); err != nil {
		return err // 自动回滚
	}
	return nil
}`, build.data.Name, build.data.Name, build.data.ModelName, strings.Join(assigns, "\n"), build.data.ModelName)
}

func (build *BuildService) generateUpdate() string {
	var updates []string
	for _, f := range build.fieldsParams {
		col := strutil.UpperFirst(strutil.CamelCase(f.ColumnName))
		if strings.ToLower(f.ColumnName) == "id" {
			continue
		}

		if f.Type == "time.Time" {
			updates = append(updates, fmt.Sprintf("\t\t\"%s\": time.Now(),", f.ColumnName))
		} else {
			updates = append(updates, fmt.Sprintf("\t\t\"%s\": p.%s,", f.ColumnName, col))

		}
	}

	return fmt.Sprintf(`func (ser *%sService) Update(id int64, p *params.%sParam) error {
	updateData := map[string]interface{}{
%s
	}
	if _, err := query.Q.%s.Where(query.Q.%s.ID.Eq(id)).Updates(updateData); err != nil {
		return err
	}
	return nil
}`, build.data.Name, build.data.Name, strings.Join(updates, "\n"), build.data.ModelName, build.data.ModelName)
}

func (build *BuildService) generateDelete() string {
	return fmt.Sprintf(`func (ser *%sService) Delete(id int64) error {
	_, err := query.Q.%s.Where(query.Q.%s.ID.Eq(id)).Delete()
	if err != nil {
		return err
	}
	return nil
}`, build.data.Name, build.data.ModelName, build.data.ModelName)
}

func (build *BuildService) generateBatchDelete() string {
	return fmt.Sprintf(`func (ser *%sService) BatchDelete(ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := query.Q.%s.Where(query.Q.%s.ID.In(ids...)).Delete()
	if err != nil {
		return err
	}
	return nil
}`, build.data.Name, build.data.ModelName, build.data.ModelName)
}
