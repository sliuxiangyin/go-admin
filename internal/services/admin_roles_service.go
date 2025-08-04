package services

import (
	"errors"
	"go-vite-tailwind-admin/internal/dal/model"
	"go-vite-tailwind-admin/internal/dal/query"
	"go-vite-tailwind-admin/internal/model/params"
	"gorm.io/gen/field"
	"time"
)

type AdminRolesService struct {
}

func NewAdminRolesService() *AdminRolesService {
	return &AdminRolesService{}
}

func (ser *AdminRolesService) Lists(param *params.ListsParam) ([]*model.AdminRole, int64, error) {
	// 分页查询数据（注意：需根据实际表结构调整字段名）
	offset := (param.Page - 1) * param.PerPage

	var adminRole = query.Q.AdminRole

	orderField, ok := adminRole.GetFieldByName(param.OrderBy)
	if !ok {
		return nil, 0, errors.New("排序字段错误")
	}
	// 根据orderDir动态设置排序方向
	var orderClause field.Expr
	if param.OrderDir == "asc" {
		orderClause = orderField.Asc()
	} else {
		orderClause = orderField.Desc()
	}
	items, count, err := adminRole.Order(orderClause).FindByPage(offset, param.PerPage)
	return items, count, err
}
func (ser *AdminRolesService) Get() error {
	return nil
}

func (ser *AdminRolesService) Save(p *params.AdminRolesParam) error {
	data := &model.AdminRole{
		Name:      p.Name,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := query.Q.AdminRole.Create(data); err != nil {
		return err // 自动回滚
	}
	return nil
}
func (ser *AdminRolesService) Update(id int64, p *params.AdminRolesParam) error {
	updateData := map[string]interface{}{
		"name":      p.Name,
		"UpdatedAt": time.Now(),
	}
	if _, err := query.Q.AdminRole.Where(query.Q.AdminRole.ID.Eq(id)).Updates(updateData); err != nil {
		return err
	}
	return nil
}
func (ser *AdminRolesService) Delete(id int64) error {
	_, err := query.Q.AdminRole.Where(query.Q.AdminRole.ID.Eq(id)).Delete()
	if err != nil {
		return err
	}
	return nil
}
func (ser *AdminRolesService) BatchDelete(ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := query.Q.AdminRole.Where(query.Q.AdminRole.ID.In(ids...)).Delete()
	if err != nil {
		return err
	}
	return nil
}
