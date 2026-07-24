package model

type SercetResponse struct {
	ID int `json:"id"`
	Key byte `json:"key"`
	Created_at string `json:"created_at"`
}