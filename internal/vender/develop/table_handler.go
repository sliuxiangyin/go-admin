package develop

import (
	"fmt"
	"github.com/duke-git/lancet/v2/fileutil"
	"github.com/duke-git/lancet/v2/strutil"
	"github.com/gofiber/fiber/v3"
	"go-vite-tailwind-admin/internal/infra/response"
	"go-vite-tailwind-admin/internal/model/params"
	"go-vite-tailwind-admin/internal/vender/develop/infra"
	"go-vite-tailwind-admin/internal/vender/develop/infra/config"
	"gorm.io/gen"
	"gorm.io/gen/field"
	"gorm.io/gorm"
	"path"
	"strconv"
)

type tableHandler struct {
	db   *gorm.DB
	conf config.Conf
}

func newTableHandler(db *gorm.DB, conf config.Conf) *tableHandler {
	return &tableHandler{db: db, conf: conf}
}

// 获取所有表
func (ctr *tableHandler) getTables(ctx fiber.Ctx) error {
	var tables []infra.TableInfo
	err := ctr.db.Raw("SELECT TABLE_NAME AS table_name, IFNULL(TABLE_COMMENT, '') AS table_comment 	FROM  information_schema.TABLES WHERE TABLE_SCHEMA =DATABASE()").Scan(&tables).Error
	if err != nil {
		return response.Error(ctx, "", err)
	}
	for i := range tables {
		tables[i].TableComment = fmt.Sprintf("%s (%s)", tables[i].TableName, tables[i].TableComment)
	}
	return response.Ok(ctx, "登录成功", fiber.Map{
		"options": tables,
	})
}

// ExistTables  已生成的表
func (ctr *tableHandler) ExistTables(ctx fiber.Ctx) error {

	suffix, err := infra.GetExistTables()
	if err != nil {
		return response.Error(ctx, "", err)
	}
	return response.Ok(ctx, "ok", fiber.Map{
		"tables": suffix,
	})
}

// GenPath gen 是否存在
func (ctr *tableHandler) GenPath(ctx fiber.Ctx) error {
	name := ctx.Query("name", "")
	if name == "" {
		return response.Error(ctx, "表名不能为空", nil)
	}
	mold := ctx.Params("mold", "")

	moldType, err := infra.ParseMold(mold)
	if err != nil {
		return response.Error(ctx, "", err)
	}

	var pathFile string
	if moldType == infra.MoldQuery {
		pathFile = path.Join("internal", "dal", "query", fmt.Sprintf("%s.gen.go", name))

	}
	if moldType == infra.MoldModel {
		pathFile = path.Join("internal", "dal", "model", fmt.Sprintf("%s.gen.go", name))
	}
	// 检查文件是否存在
	queryExists := fileutil.IsExist(pathFile)

	isEmpty := !(queryExists) // 如果两个都不存在，isEmpty 为 true

	return response.Ok(ctx, "ok", fiber.Map{
		"path":     pathFile,
		"is_empty": isEmpty,
	})
}

// SaveGen 保存需要生成的model
func (ctr *tableHandler) SaveGen(ctx fiber.Ctx) error {

	return nil
}

// Generate 生成Gen
func (ctr *tableHandler) Generate(ctx fiber.Ctx) error {
	mold := ctx.Params("mold", "")
	if mold == "" {
		return response.Error(ctx, "参数不能为空", nil)
	}

	type Querier interface{}

	g := infra.GetNewGenerator(ctr.db)
	dataMap := map[string]func(columnType gorm.ColumnType) (dataType string){
		"tinyint":   func(columnType gorm.ColumnType) (dataType string) { return "int64" },
		"smallint":  func(columnType gorm.ColumnType) (dataType string) { return "int64" },
		"mediumint": func(columnType gorm.ColumnType) (dataType string) { return "int64" },
		"int":       func(columnType gorm.ColumnType) (dataType string) { return "int64" },
		"bigint":    func(columnType gorm.ColumnType) (dataType string) { return "int64" },
	}
	g.WithDataTypeMap(dataMap)
	var allModels = make([]interface{}, 0)
	if mold == "model" {
		err := fileutil.RemoveDir(path.Join(config.RootPath, "internal", "dal"))
		if err != nil {
			return response.Error(ctx, "", err)
		}
		type postEntity struct {
			Tables []string `json:"tables"`
		}
		var req postEntity
		err = ctx.Bind().JSON(&req)
		if err != nil {
			return response.Error(ctx, "", err)
		}

		for i := range req.Tables {
			allModels = append(allModels, g.GenerateModel(req.Tables[i]))
		}
	}
	if mold == "query" {
		var err error

		var tables = make([]string, 0)
		tables, err = infra.GetExistTables()
		if err != nil {
			return response.Error(ctx, "", err)
		}
		var rows []infra.AssociationsModel
		err = ctr.db.Table("gen_conf").Find(&rows).Error
		if err != nil {
			return response.Error(ctx, "", err)
		}

		tableSet := make(map[string]bool)
		for _, row := range rows {
			tableSet[row.TableName] = true
		}
		var filteredTables []string
		// 过滤 tables
		for _, tbl := range tables {
			if !tableSet[tbl] {
				filteredTables = append(filteredTables, tbl)
			}
		}
		tables = filteredTables
		for _, table := range tables {
			allModels = append(allModels, g.GenerateModel(table))
		}

		grouped := make(map[string][]infra.AssociationsModel)
		for _, item := range rows {
			grouped[item.TableName] = append(grouped[item.TableName], item)
		}
		for tableName, group := range grouped {
			var opts = make([]gen.ModelOpt, 0)
			for _, item := range group {
				relationshipType := infra.RelationshipMap[item.Relationship]
				relationshipTable := g.GenerateModel(item.RelationTableName)
				switch relationshipType {
				case field.HasOne:
					opts = append(opts, gen.FieldRelate(field.HasOne, item.RelationFieldName, relationshipTable, &field.RelateConfig{
						GORMTag: field.GormTag{
							"foreignKey": []string{item.Extend.ForeignKey},
							"references": []string{item.Extend.ReferencesKey}},
					}))
					break
				case field.HasMany:
					opts = append(opts, gen.FieldRelate(field.HasMany, item.RelationFieldName, relationshipTable, &field.RelateConfig{
						GORMTag: field.GormTag{
							"foreignKey": []string{item.Extend.ForeignKey},
							"references": []string{item.Extend.ReferencesKey}},
					}))
					break
				case field.BelongsTo:
					opts = append(opts, gen.FieldRelate(field.BelongsTo, item.RelationFieldName, relationshipTable, &field.RelateConfig{
						GORMTag: field.GormTag{
							"foreignKey": []string{item.Extend.ForeignKey},
							"references": []string{item.Extend.ReferencesKey}},
					}))
					break
				case field.Many2Many:
					opts = append(opts, gen.FieldRelate(field.Many2Many, item.RelationFieldName, relationshipTable, &field.RelateConfig{
						GORMTag: field.GormTag{
							"many2many":      []string{item.Extend.Many2many},
							"joinForeignKey": []string{item.Extend.ForeignKey},
							"JoinReferences": []string{item.Extend.ReferencesKey}},
					}))
					break
				default:

				}
			}
			allModels = append(allModels, g.GenerateModel(tableName, opts...))
		}
	}
	err := GenerateModel(allModels)
	if err != nil {
		return err
	}
	g.ApplyBasic(allModels...)
	g.ApplyInterface(func(Querier) {}, allModels...)
	// 执行生成
	g.Execute()
	return response.Ok(ctx, "ok", fiber.Map{})
}

// GetTablesFields 获取数据表字段
func (ctr *tableHandler) GetTablesFields(ctx fiber.Ctx) error {
	name := ctx.Query("name", "")
	if name == "" {
		return response.Ok(ctx, "登录成功", fiber.Map{
			"options": map[string]interface{}{},
		})
	}

	g := infra.GetNewGenerator(ctr.db)
	model := g.GenerateModel(name)
	var columns = make([]string, 0)
	for i := range model.Fields {
		columns = append(columns, model.Fields[i].Name)
	}
	return response.Ok(ctx, "ok", fiber.Map{
		"options": columns,
	})
}

func (ctr *tableHandler) Associations(ctx fiber.Ctx) error {

	_ = ctr.db.Exec("CREATE TABLE  IF NOT EXISTS  `gen_conf` (\n  `id` int NOT NULL AUTO_INCREMENT,\n  `table_name` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '主表',\n  `relation_table_name` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '关联表',\n  `relation_field_name` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '关联字段名称',\n  `relationship` enum('Norm','HasOne','HasMany','BelongsTo','Many2Many') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '关联类型',\n  `extend` json DEFAULT NULL COMMENT '其它条件',\n  PRIMARY KEY (`id` DESC),\n  KEY `table_name` (`table_name`,`relation_field_name`)\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;")

	var rows []infra.AssociationsModel
	param := params.ListsParam{
		Page:     1,
		PerPage:  50,
		OrderBy:  "id",
		OrderDir: "desc",
	}

	if ctx.Query("page") != "" {
		param.Page, _ = strconv.Atoi(ctx.Query("page"))
	}

	if ctx.Query("perPage") != "" {
		param.PerPage, _ = strconv.Atoi(ctx.Query("perPage"))
	}
	offset := (param.Page - 1) * param.PerPage
	err := ctr.db.Table("gen_conf").Order("id DESC").Offset(offset).Limit(param.PerPage).Find(&rows).Error
	if err != nil {
		return response.Error(ctx, "", err)
	}
	type totalEntry struct {
		Total int
	}
	var totalResult totalEntry
	err = ctr.db.Table("gen_conf").Select("count(id) as total").Find(&totalResult).Error
	if err != nil {
		return response.Error(ctx, "", err)
	}
	return response.Ok(ctx, "ok", fiber.Map{
		"items": rows,
		"total": totalResult.Total,
	})
}
func (ctr *tableHandler) AssociationsSave(ctx fiber.Ctx) error {
	var req = new(infra.AssociationsModel)
	if err := ctx.Bind().JSON(req); err != nil {
		return response.Error(ctx, "参数解析失败", err)
	}

	var queryCount = ctr.db.Table("gen_conf").Where("table_name=?", req.TableName).Where("relation_field_name=?", req.RelationFieldName)
	if req.ID > 0 {
		queryCount.Where("id <> ?", req.ID)
	}
	if req.Relationship == "Norm" {
		queryCount.Where("table_name=?", req.TableName)
	}
	var count int64
	err := queryCount.Count(&count).Error
	if err != nil {
		return response.Error(ctx, "", err)
	}
	if count > 0 {
		if req.Relationship == "Norm" {
			return response.Error(ctx, "已存在模型", nil)
		}
		return response.Error(ctx, "已存在关联", nil)
	}
	req.RelationFieldName = strutil.UpperFirst(req.RelationFieldName)
	if req.ID > 0 {
		println(fmt.Sprintf("%+v \n", req))
		err = ctr.db.Table("gen_conf").Save(&req).Error
	} else {
		err = ctr.db.Table("gen_conf").Create(&req).Error
	}
	if err != nil {
		return response.Error(ctx, "", err)
	}
	return response.Ok(ctx, "ok", fiber.Map{})
}
func (ctr *tableHandler) AssociationsDelete(ctx fiber.Ctx) error {
	var req struct {
		IDs []int64 `json:"ids"`
	}

	// 解析 JSON 请求体
	if err := ctx.Bind().JSON(&req); err != nil || len(req.IDs) == 0 {
		return response.Error(ctx, "缺少参数或格式错误", err)
	}

	// 删除
	if err := ctr.db.Table("gen_conf").Where("id IN ?", req.IDs).Delete(nil).Error; err != nil {
		return response.Error(ctx, "删除失败", err)
	}

	return response.Ok(ctx, "删除成功", nil)
}
