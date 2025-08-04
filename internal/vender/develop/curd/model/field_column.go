package model

// FieldColumn 模型字段
type FieldColumn struct {
	Name          string        `json:"name"`
	Type          string        `json:"type"`
	ColumnName    string        `json:"column_name"`
	ColumnComment string        `json:"column_comment"`
	FieldType     string        `json:"field_type"`              //array  key
	ChildColumns  []FieldColumn `json:"child_columns,omitempty"` //array  key
}
