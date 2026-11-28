package model

type Secret struct {
	ID    string `json: "id"`
	Key   string `json:"key"`
	Value string `json:"value"`
}
