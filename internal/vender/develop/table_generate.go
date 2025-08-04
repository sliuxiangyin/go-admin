package develop

import (
	"fmt"
	structs "github.com/duke-git/lancet/v2/structs"
	"go-vite-tailwind-admin/internal/vender/develop/infra"
	"os"
	"path"
	"strings"
)

func GenerateModel(allModels []interface{}) error {
	var modelLines []string
	var modelStructLines []string
	for _, model := range allModels {

		s := structs.New(model)

		tableName, isOk := s.Field("TableName")
		if !isOk {
			break
		}
		modelStructName, isOk := s.Field("ModelStructName")
		if !isOk {
			break
		}
		modelLines = append(modelLines, fmt.Sprintf("\t\"%s\": %s{},", tableName.Value(), modelStructName.Value()))
		modelStructLines = append(modelStructLines, fmt.Sprintf("\t\"%s\": \"%s\",", modelStructName.Value(), tableName.Value()))
	}
	// 拼接 model.go 内容
	content := `package model

var modelRegistry = map[string]interface{}{
` + strings.Join(modelLines, "\n") + `
}
var modelStructTableName = map[string]string{
` + strings.Join(modelStructLines, "\n") + `
}
func GetModel(name string) (interface{}, bool) {
	 v,ok:=modelRegistry[name]
	 return v,ok
}
func GetTableName(name string) (string ,bool) {
	v,ok:= modelStructTableName[name]
	return v,ok
}
func GetStructNameByTableName(tableName string) (string, bool) {
	for k, v := range modelStructTableName {
		if v == tableName {
			return k, true
		}
	}
	return "", false
}
`
	// 写入到 internal/dal/model/model.go
	modelPath := path.Join(infra.GetDalPath(), "model", "model.go")
	err := os.MkdirAll(path.Dir(modelPath), os.ModePerm)
	if err != nil {
		return err
	}
	err = os.WriteFile(modelPath, []byte(content), 0644)
	if err != nil {
		return err
	}
	return nil
}
