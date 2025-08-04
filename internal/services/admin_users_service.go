package services

import (
	"errors"
	"go-vite-tailwind-admin/internal/dal/model"
	"go-vite-tailwind-admin/internal/dal/query"
	"go-vite-tailwind-admin/internal/model/params"
	"gorm.io/gen/field"
	"time"
)

type AdminUsersService struct {
}

func NewAdminUsersService() *AdminUsersService {
	return &AdminUsersService{}
}

func (ser *AdminUsersService) Index(param *params.ListsParam) ([]*model.AdminUser, int64, error) {
	// 分页查询数据（注意：需根据实际表结构调整字段名）
	offset := (param.Page - 1) * param.PerPage

	var adminUser = query.Q.AdminUser
	orderField, ok := adminUser.GetFieldByName(param.OrderBy)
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
	items, count, err := adminUser.Select(
		adminUser.ID,
		adminUser.Username,
		adminUser.Email,
		adminUser.Phone,
		adminUser.Avatar,
		adminUser.Status,
		adminUser.CreatedAt,
		adminUser.UpdatedAt,
	).Omit(adminUser.Password).Preload(adminUser.Roles.Select(query.Q.AdminRole.ID, query.Q.AdminRole.Name)).Order(orderClause).FindByPage(offset, param.PerPage)
	return items, count, err
}
func (ser *AdminUsersService) Get() error {
	return nil
}

// Save 保存用户并关联角色（新增事务和角色关联逻辑）
func (ser *AdminUsersService) Save(p *params.AdminUserParam) error {
	// 开启事务
	return query.Q.Transaction(func(tx *query.Query) error {
		// 1. 创建用户记录
		user := &model.AdminUser{
			Username:  p.Username,
			Password:  p.Password,
			Email:     p.Email,
			Phone:     p.Phone,
			Avatar:    p.Avatar,
			Status:    p.Status,
			CreatedAt: time.Now(),
		}
		if err := tx.AdminUser.Create(user); err != nil {
			return err // 自动回滚
		}

		// 2. 关联角色（如果有选中的角色）
		if len(p.Roles) > 0 {
			var userRoles []*model.AdminUserRole
			for _, roleID := range p.Roles {
				userRoles = append(userRoles, &model.AdminUserRole{
					UserID:    user.ID,
					RoleID:    roleID,
					CreatedAt: time.Now(),
				})
			}
			// 批量插入角色关联
			if err := tx.AdminUserRole.Save(userRoles...); err != nil {
				return err // 自动回滚
			}
		}
		return nil // 自动提交
	})
}
func (ser *AdminUsersService) Update(id uint64, p *params.AdminUserParam) error {
	// 开启事务
	return query.Q.Transaction(func(tx *query.Query) error {
		// 1. 更新用户基本信息
		updateData := map[string]interface{}{
			"username":   p.Username,
			"email":      p.Email,
			"phone":      p.Phone,
			"avatar":     p.Avatar,
			"status":     p.Status,
			"updated_at": time.Now(),
		}
		if p.Password != "" {
			updateData["password"] = p.Password
		}
		if _, err := tx.AdminUser.Where(tx.AdminUser.ID.Eq(int64(id))).Updates(updateData); err != nil {
			return err // 自动回滚
		}

		// 2. 删除旧的角色关联
		if _, err := tx.AdminUserRole.Where(tx.AdminUserRole.UserID.Eq(int64(id))).Delete(); err != nil {
			return err // 自动回滚
		}

		// 3. 插入新的角色关联（如果有选中的角色）
		if len(p.Roles) > 0 {
			var userRoles []*model.AdminUserRole
			for _, roleID := range p.Roles {
				userRoles = append(userRoles, &model.AdminUserRole{
					UserID:    int64(id),
					RoleID:    roleID,
					CreatedAt: time.Now(),
				})
			}
			if err := tx.AdminUserRole.Save(userRoles...); err != nil {
				return err // 自动回滚
			}
		}
		return nil // 自动提交
	})
}

// Delete 删除用户（新增角色关联删除逻辑）
func (ser *AdminUsersService) Delete(id int64) error {
	// 开启事务保证原子性
	return query.Q.Transaction(func(tx *query.Query) error {
		// 1. 先删除该用户的角色关联
		_, err := tx.AdminUserRole.Where(tx.AdminUserRole.UserID.Eq(id)).Delete()
		if err != nil {
			return err // 关联删除失败时自动回滚
		}

		// 2. 再删除用户记录
		_, err = tx.AdminUser.Where(tx.AdminUser.ID.Eq(id)).Delete()
		return err // 自动提交或回滚
	})
}

// BatchDelete 批量删除用户（新增角色关联删除逻辑）
func (ser *AdminUsersService) BatchDelete(ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	// 开启事务保证原子性
	return query.Q.Transaction(func(tx *query.Query) error {
		// 1. 先删除批量用户的角色关联
		_, err := tx.AdminUserRole.Where(tx.AdminUserRole.UserID.In(ids...)).Delete()
		if err != nil {
			return err // 关联删除失败时自动回滚
		}

		// 2. 再删除用户记录
		_, err = tx.AdminUser.Where(tx.AdminUser.ID.In(ids...)).Delete()
		return err // 自动提交或回滚
	})
}

// GetRoles 查询所有可用角色（返回amis select需要的label-value格式）
func (ser *AdminUsersService) GetRoles() ([]*params.SelectOption, error) {
	// 查询数据库中的角色表（假设表名为admin_role，字段为id和name）
	roles, err := query.Q.AdminRole.Select(
		query.Q.AdminRole.ID,
		query.Q.AdminRole.Name,
	).Find()
	if err != nil {
		return nil, err
	}

	// 转换为amis需要的label-value格式
	var options []*params.SelectOption
	for _, role := range roles {
		options = append(options, &params.SelectOption{
			Label: role.Name, // 角色名称作为显示文本
			Value: role.ID,   // 角色ID作为选项值
		})
	}
	return options, nil
}
