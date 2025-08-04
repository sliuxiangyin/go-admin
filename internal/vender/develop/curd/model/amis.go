package model

import "encoding/json"

type AmisInput struct {
	Type     string `json:"type"`
	Name     string `json:"name"`
	Label    string `json:"label"`
	Required *bool  `json:"required,omitempty"`
	Hidden   *bool  `json:"hidden,omitempty"`
}

func (r *AmisInput) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

type AmisColumn struct {
	Name  string `json:"name"`
	Label string `json:"label"`
}

func (r *AmisColumn) Marshal() ([]byte, error) {
	return json.Marshal(r)
}
