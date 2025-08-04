package params

// SelectOption amis select组件需要的选项格式
type SelectOption struct {
	Label    string          `json:"label"`              // 显示文本
	Value    int64           `json:"value"`              // 选项值
	Children []*SelectOption `json:"children,omitempty"` // 子节点
}
