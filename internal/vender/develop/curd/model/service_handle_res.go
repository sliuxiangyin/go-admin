package model

type ServiceHandleRes struct {
	Save        string `json:"save"`
	Update      string `json:"update"`
	Delete      string `json:"delete"`
	BatchDelete string `json:"batchDelete"`
}
