package model

type GenerateConf struct {
	PageName  string
	ModelName string
	//model 请求参数地址
	ParamsOut string
	//request 请求参数 地址
	RequestOut  string
	HandlerTmpl string
	PageTmpl    string
	ServiceTmpl string
	HandlerOut  string
	ServiceOut  string
	PageOut     string
	RoutePath   string
	IsForce     bool
	//前端传递模型字段
	Fields []CurdFieldsParams
	//模型字段
	Columns []FieldColumn
}
