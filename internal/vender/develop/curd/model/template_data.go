package model

type TemplateData struct {
	FileName       string `json:"fileName"`
	Name           string `json:"name"`
	NameCamelCase  string `json:"nameCamelCase"`
	ModelName      string `json:"modelName"`
	ModelCamelCase string `json:"modelCamelCase"`
}
