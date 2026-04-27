package models

type Hospital struct {
	ID   int    `json:"id,omitempty"`
	Name string `json:"name"`
	Code string `json:"code"`
}
