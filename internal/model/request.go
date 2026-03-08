package model

type Request struct {
	Operation string `json:"operation"`
	Content   string `json:"content"`
}
