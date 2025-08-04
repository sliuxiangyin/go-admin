package services

import (
	"go-vite-tailwind-admin/internal/dal/model"
	"go-vite-tailwind-admin/internal/dal/query"
	"go-vite-tailwind-admin/internal/model/params"
	"time"
)

type AdminMenusService struct {
}

// 新增：嵌套菜单结构体（包含子菜单）
type AdminMenuTree struct {
	*model.AdminMenu                  // 继承原始菜单字段
	Children         []*AdminMenuTree `json:"children"` // 子菜单
}

func NewAdminMenusService() *AdminMenusService {
	return &AdminMenusService{}
}

func (ser *AdminMenusService) Lists(param *params.ListsParam) ([]*AdminMenuTree, int64, error) {
	// 1. 查询所有菜单（含完整字段）并按ParentID分组
	allMenus, err := query.Q.AdminMenu.Order(
		query.Q.AdminMenu.OrderNum.Desc(), // 按排序号升序排列
	).Find()
	if err != nil {
		return nil, 0, err
	}

	// 2. 构建菜单分组：parentID -> 子菜单列表
	menuMap := make(map[int64][]*model.AdminMenu)
	for _, menu := range allMenus {
		menuMap[menu.ParentID] = append(menuMap[menu.ParentID], menu)
	}

	// 3. 获取顶层菜单（ParentID=0）并分页
	topMenus := menuMap[0]        // 所有顶层菜单
	total := int64(len(topMenus)) // 分页总数为顶层菜单数量

	// 计算分页范围
	offset := (param.Page - 1) * param.PerPage
	if offset > len(topMenus) {
		return []*AdminMenuTree{}, total, nil
	}
	end := offset + param.PerPage
	if end > len(topMenus) {
		end = len(topMenus)
	}
	pagedTopMenus := topMenus[offset:end]

	// 4. 递归构建嵌套结构
	var buildTree func(parentID int64) []*AdminMenuTree
	buildTree = func(parentID int64) []*AdminMenuTree {
		var children []*AdminMenuTree
		for _, menu := range menuMap[parentID] {
			// 递归生成子菜单
			node := &AdminMenuTree{
				AdminMenu: menu,
				Children:  buildTree(menu.ID),
			}
			children = append(children, node)
		}
		return children
	}

	// 5. 生成当前页的嵌套菜单列表
	var result []*AdminMenuTree
	for _, topMenu := range pagedTopMenus {
		result = append(result, &AdminMenuTree{
			AdminMenu: topMenu,
			Children:  buildTree(topMenu.ID),
		})
	}

	return result, total, nil
}

// Options 返回标准树形结构（包含children字段）
func (ser *AdminMenusService) Options(keyword string) ([]*params.SelectOption, error) {
	// 查询所有菜单并按OrderNum升序排列（数值越小越靠前）
	menus, err := query.Q.AdminMenu.Select(
		query.Q.AdminMenu.ID,
		query.Q.AdminMenu.Name,
		query.Q.AdminMenu.ParentID,
	).Order(query.Q.AdminMenu.OrderNum.Desc()).Find() // 按顺序排列保证树结构正确
	if err != nil {
		return nil, err
	}

	// 构建菜单树：parentID -> 子菜单列表
	menuMap := make(map[int64][]*model.AdminMenu)
	for _, menu := range menus {
		menuMap[menu.ParentID] = append(menuMap[menu.ParentID], menu)
	}

	// 递归构建树形结构
	var buildTree func(parentID int64) []*params.SelectOption
	buildTree = func(parentID int64) []*params.SelectOption {
		var tree []*params.SelectOption
		for _, menu := range menuMap[parentID] {
			// 创建当前节点
			node := &params.SelectOption{
				Label: menu.Name,
				Value: menu.ID,
			}
			// 递归获取子节点
			node.Children = buildTree(menu.ID)
			tree = append(tree, node)
		}
		return tree
	}

	// 顶级菜单（value=0）的子节点作为根树
	rootChildren := buildTree(0)
	// 最终返回包含顶级菜单的数组（如果需要顶级菜单作为根节点）
	return []*params.SelectOption{
		{
			Label:    "顶级菜单",
			Value:    0,
			Children: rootChildren,
		},
	}, nil
}

func (ser *AdminMenusService) Save(p *params.AdminMenusParam) error {
	data := &model.AdminMenu{
		ParentID:  p.ParentId,
		Name:      p.Name,
		Type:      p.Type,
		Path:      p.Path,
		Component: p.Component,
		Redirect:  p.Redirect,
		RouteName: p.RouteName,
		Icon:      p.Icon,
		OrderNum:  p.OrderNum,
		Visible:   p.Visible,
		APIURL:    p.ApiUrl,
		Method:    p.Method,
		Status:    p.Status,
	}
	if err := query.Q.AdminMenu.Create(data); err != nil {
		return err // 自动回滚
	}
	return nil
}
func (ser *AdminMenusService) Update(id int64, p *params.AdminMenusParam) error {
	updateData := map[string]interface{}{
		"parent_id":  p.ParentId,
		"name":       p.Name,
		"type":       p.Type,
		"path":       p.Path,
		"component":  p.Component,
		"redirect":   p.Redirect,
		"route_name": p.RouteName,
		"icon":       p.Icon,
		"order_num":  p.OrderNum,
		"visible":    p.Visible,
		"api_url":    p.ApiUrl,
		"method":     p.Method,
		"status":     p.Status,
		"created_at": time.Now(),
		"updated_at": time.Now(),
	}
	if _, err := query.Q.AdminMenu.Where(query.Q.AdminMenu.ID.Eq(id)).Updates(updateData); err != nil {
		return err
	}
	return nil
}
func (ser *AdminMenusService) Delete(id int64) error {
	_, err := query.Q.AdminMenu.Where(query.Q.AdminMenu.ID.Eq(id)).Delete()
	if err != nil {
		return err
	}
	return nil
}
func (ser *AdminMenusService) BatchDelete(ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := query.Q.AdminMenu.Where(query.Q.AdminMenu.ID.In(ids...)).Delete()
	if err != nil {
		return err
	}
	return nil
}
