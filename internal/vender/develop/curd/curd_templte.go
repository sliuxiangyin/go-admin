package curd

import (
	"bytes"
	"fmt"
	"github.com/duke-git/lancet/v2/maputil"
	"github.com/duke-git/lancet/v2/structs"
	"github.com/duke-git/lancet/v2/strutil"
	"go-vite-tailwind-admin/internal/vender/develop/curd/build"
	"go-vite-tailwind-admin/internal/vender/develop/curd/model"
	"os"
	"path"
	"path/filepath"
	"strings"
	"text/template"
)

type CurdTemplate struct {
	curdService *CurdService
}

func NewCurdTemplate(curdService *CurdService) *CurdTemplate {
	return &CurdTemplate{curdService}
}

func (t *CurdTemplate) Generate(conf model.GenerateConf) error {
	var err error
	name := strings.TrimSuffix(conf.PageName, "_handler.go") // 提取name：home
	data := model.TemplateData{
		FileName:       conf.PageName,
		Name:           strutil.UpperFirst(strutil.CamelCase(name)),
		NameCamelCase:  strutil.CamelCase(name),
		ModelName:      conf.ModelName,
		ModelCamelCase: strutil.CamelCase(conf.ModelName),
	}
	conf.HandlerOut = path.Join(conf.HandlerOut, fmt.Sprintf("%s_handler.go", data.FileName))
	conf.ServiceOut = path.Join(conf.ServiceOut, fmt.Sprintf("%s_service.go", data.FileName))
	conf.ParamsOut = path.Join(conf.ParamsOut, fmt.Sprintf("%s.go", data.FileName))
	conf.RequestOut = path.Join(conf.RequestOut, fmt.Sprintf("%s.go", data.FileName))
	conf.PageOut = path.Join(conf.PageOut, fmt.Sprintf("%s.js", data.FileName))

	err = t.generateParams(data.FileName, "Param", conf.ParamsOut, conf.Fields)
	if err != nil {
		return err
	}
	err = t.generateRequest(data.FileName, conf.RequestOut, conf.Fields)
	if err != nil {
		return err
	}
	err = t.generatePage(conf.PageTmpl, conf.PageOut, data, conf.Fields, conf.IsForce)
	if err != nil {
		fmt.Println(err)
		return err
	}

	err = t.generateFile(conf.HandlerTmpl, conf.HandlerOut, data, conf.Fields, conf.IsForce, func(data model.TemplateData, fieldsParams []model.CurdFieldsParams) (map[string]any, error) {
		return build.NewBuildHandle(data, fieldsParams, conf.Columns).Build()
	})
	if err != nil {
		return err
	}
	err = t.generateFile(conf.ServiceTmpl, conf.ServiceOut, data, conf.Fields, conf.IsForce, func(data model.TemplateData, fieldsParams []model.CurdFieldsParams) (map[string]any, error) {
		return build.NewBuildService(data, fieldsParams, conf.Columns).Build()
	})
	if err != nil {
		return err
	}
	err = t.injectRoute(conf.RoutePath, data)
	if err != nil {
		return err
	}
	return nil
}

type generateFileCallback func(data model.TemplateData, fieldsParams []model.CurdFieldsParams) (map[string]any, error)

func createStruct(name string, suffix string, isValidate bool, fieldsParams []model.CurdFieldsParams) string {
	var b strings.Builder
	structName := strutil.UpperFirst(strutil.CamelCase(name))
	b.WriteString(fmt.Sprintf("type %s%s struct {\n", structName, suffix))
	for _, field := range fieldsParams {
		fieldName := strutil.UpperFirst(strutil.CamelCase(field.ColumnName))
		fieldType := field.Type
		validatorStr := ""
		if isValidate {
			validatorStr = fmt.Sprintf("validate:\"%s\"", field.Validates)
		}
		tag := fmt.Sprintf("`json:\"%s\" %s label:\"%s\"`", field.ColumnName, validatorStr, field.ColumnComment)
		comment := "// " + field.ColumnComment
		b.WriteString(fmt.Sprintf("\t%s\t%s\t%s\t%s\n", fieldName, fieldType, tag, comment))
	}
	b.WriteString("}")
	return b.String()

}
func (t *CurdTemplate) generateRequest(name string, outputPath string, fieldsParams []model.CurdFieldsParams) error {

	createReq := createStruct(name, "CreateReq", true, fieldsParams)
	updateReq := createStruct(name, "UpdateReq", true, fieldsParams)

	content := "package request\n\n"
	if strings.Contains(createReq, "time.Time") {
		content += "import \"time\"\n\n"
	}
	content += createReq
	content += fmt.Sprintf("\n %s", updateReq)
	return os.WriteFile(outputPath, []byte(content), 0644)
}
func (t *CurdTemplate) generateParams(name string, suffix string, outputPath string, fieldsParams []model.CurdFieldsParams) error {

	structCode := createStruct(name, suffix, false, fieldsParams)
	content := "package params\n\n"
	if strings.Contains(structCode, "time.Time") {
		content += "import \"time\"\n\n"
	}
	content += structCode
	return os.WriteFile(outputPath, []byte(content), 0644)
}
func (t *CurdTemplate) generateFile(tmplPath, outputPath string, data model.TemplateData, fieldsParams []model.CurdFieldsParams, force bool, callback generateFileCallback) error {
	if _, err := os.Stat(outputPath); err == nil && !force {
		fmt.Printf("Skip: %s already exists. Use --force to overwrite.\n", outputPath)
		return nil
	}
	fmt.Printf("Generating %s ...\n", outputPath)

	tmplContent, err := os.ReadFile(tmplPath)
	if err != nil {
		return err
	}
	tmpl, err := template.New("tmpl").Parse(string(tmplContent))
	if err != nil {
		return err
	}
	var buf bytes.Buffer

	toMap, err := structs.New(data).ToMap()
	if err != nil {
		return err
	}
	buildMap, err := callback(data, fieldsParams)
	if err != nil {
		return err
	}
	if err := tmpl.Execute(&buf, maputil.Merge(toMap, buildMap)); err != nil {
		return err
	}

	err = os.MkdirAll(filepath.Dir(outputPath), os.ModePerm)
	if err != nil {
		return err
	}
	return os.WriteFile(outputPath, buf.Bytes(), 0644)
}
func (t *CurdTemplate) injectRoute(routePath string, data model.TemplateData) error {
	content, err := os.ReadFile(routePath)
	if err != nil {
		return err
	}
	code := string(content)

	startMarker := "// --- auto:register:start ---"
	endMarker := "// --- auto:register:end ---"

	startIdx := strings.Index(code, startMarker)
	endIdx := strings.Index(code, endMarker)
	if startIdx == -1 || endIdx == -1 || startIdx > endIdx {
		return fmt.Errorf("cannot find route markers")
	}

	// 提取注册区域并按行处理
	existingBlock := code[startIdx+len(startMarker) : endIdx]
	existingLines := strings.Split(strings.TrimSpace(existingBlock), "\n")

	// 要插入的新注册行
	newLine := fmt.Sprintf(`handlers.New%sHandler(adminRoute.Group("/%s").Name("%s"), services.New%sService())`, data.Name, data.NameCamelCase, data.NameCamelCase, data.Name)

	// 检查是否已存在相同行（去除空白后比较）
	alreadyExists := false
	for _, line := range existingLines {
		if strings.TrimSpace(line) == newLine {
			alreadyExists = true
			break
		}
	}

	// 如果不存在，追加注册代码（带缩进）
	if !alreadyExists {
		existingLines = append(existingLines, "\t"+newLine)
	}

	// 重新拼接中间注册块
	finalBlock := "\n" + strings.Join(existingLines, "\n") + "\n"

	// 拼接最终代码并写入文件
	newCode := code[:startIdx+len(startMarker)] + finalBlock + code[endIdx:]
	return os.WriteFile(routePath, []byte(newCode), 0644)
}
func (t *CurdTemplate) generatePage(tmplPath, outputPath string, data model.TemplateData, fieldsParams []model.CurdFieldsParams, force bool) error {
	if _, err := os.Stat(outputPath); err == nil && !force {
		fmt.Printf("Skip: %s already exists. Use --force to overwrite.\n", outputPath)
		return nil
	}
	fmt.Printf("Generating %s ...\n", outputPath)

	var pageInputs strings.Builder
	var pageColumns strings.Builder

	for _, param := range fieldsParams {
		column := model.AmisColumn{
			Name:  param.ColumnName,
			Label: param.ColumnComment,
		}

		input := model.AmisInput{
			Type:     "input-text",
			Name:     param.ColumnName,
			Label:    param.ColumnComment,
			Required: param.Required,
			Hidden:   param.Hidden,
		}
		columnMarshal, err := column.Marshal()
		if err != nil {
			continue
		}
		inputMarshal, err := input.Marshal()
		if err != nil {
			continue
		}
		pageInputs.WriteString(fmt.Sprintf("\r\n %s,\r\n", inputMarshal))
		pageColumns.WriteString(fmt.Sprintf("\r\n %s,\r\n", columnMarshal))
	}

	tmplContent, err := os.ReadFile(tmplPath)
	if err != nil {
		return err
	}
	tmpl, err := template.New("tmpl").Parse(string(tmplContent))
	if err != nil {
		return err
	}
	var buf bytes.Buffer

	toMap, err := structs.New(data).ToMap()
	if err != nil {
		return err
	}
	toMap["pageColumns"] = pageColumns.String()
	toMap["pageInputs"] = pageInputs.String()

	if err := tmpl.Execute(&buf, toMap); err != nil {
		return err
	}

	err = os.MkdirAll(filepath.Dir(outputPath), os.ModePerm)
	if err != nil {
		return err
	}
	return os.WriteFile(outputPath, buf.Bytes(), 0644)
}
