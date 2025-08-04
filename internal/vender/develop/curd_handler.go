package develop

import (
	"github.com/gofiber/fiber/v3"
	"go-vite-tailwind-admin/internal/dal/model"
	"go-vite-tailwind-admin/internal/infra/response"
	"go-vite-tailwind-admin/internal/vender/develop/curd"
	model2 "go-vite-tailwind-admin/internal/vender/develop/curd/model"
	"go-vite-tailwind-admin/internal/vender/develop/infra/config"
	"gorm.io/gorm"
)

type curdHandler struct {
	db      *gorm.DB
	conf    config.Conf
	service *curd.CurdService
}

func newCurdHandler(db *gorm.DB, conf config.Conf) *curdHandler {
	return &curdHandler{db: db, conf: conf, service: &curd.CurdService{}}
}

func (ctr *curdHandler) index() {

}

func (ctr *curdHandler) getColumns(ctx fiber.Ctx) error {
	var name = ctx.Params("name")
	columns, err := ctr.service.GetColumns(ctr.db, name)
	if err != nil {
		return response.Error(ctx, "无法生成", err)
	}
	//model := g.GenerateModel(name)
	//result := model.Relations()
	//println(result)
	//for _, field := range model.Fields {
	//
	//	println(fmt.Sprintf("%s - %s - %s - %s - %v", field.Name, field.Type, field.ColumnName, field.ColumnComment, field.Relation))
	//}
	//genPath := path.Join(config.RootPath, "internal", "dal", "model", fmt.Sprintf("%s.gen.go", name))
	return response.Ok(ctx, "表名不能为空", fiber.Map{
		"options": columns,
	})
}

func (ctr *curdHandler) generate(ctx fiber.Ctx) error {

	curdTemplate := curd.NewCurdTemplate(ctr.service)
	var err error
	var req model2.CurdParams
	err = ctx.Bind().JSON(&req)
	if err != nil {
		return response.Error(ctx, "", err)
	}
	name, _ := model.GetStructNameByTableName(req.Model)
	if name == "" {
		return response.Error(ctx, "模型不存在", nil)
	}

	columns, err := ctr.service.GetColumns(ctr.db, req.Model)
	if err != nil {
		return response.Error(ctx, "", err)
	}
	err = curdTemplate.Generate(model2.GenerateConf{
		PageName:    req.PageName,
		ModelName:   name,
		ParamsOut:   ctr.conf.ParamsOut,
		RequestOut:  ctr.conf.RequestOut,
		PageTmpl:    ctr.conf.PageTmpl,
		HandlerTmpl: ctr.conf.HandlerTmpl,
		ServiceTmpl: ctr.conf.ServiceTmpl,
		HandlerOut:  ctr.conf.HandlerOut,
		ServiceOut:  ctr.conf.ServiceOut,
		PageOut:     ctr.conf.PageOut,
		RoutePath:   ctr.conf.RoutePath,
		IsForce:     true,
		Fields:      req.Fields,
		Columns:     columns,
	})
	if err != nil {

		return response.Error(ctx, "", err)
	}
	return response.Ok(ctx, "ok", err)
}
