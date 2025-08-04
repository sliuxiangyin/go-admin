package model

type CurdParams struct {
	Model    string             `json:"model"`
	PageName string             `json:"page_name"`
	Fields   []CurdFieldsParams `json:"fields"`
}

type CurdFieldsParams struct {
	ColumnComment string `json:"column_comment"`
	FieldType     string `json:"field_type"`
	Type          string `json:"type"`
	ColumnName    string `json:"column_name"`
	Validates     string `json:"validate"`
	Required      *bool  `json:"required"`
	Hidden        *bool  `json:"hidden"`
}
