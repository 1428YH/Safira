package model

import "time"

type Secret struct {
	ID    int    `json:"id"`
	Key   string `json:"key"`
	Value []byte `json:"value"`
}

type SecretResponse struct {
	ID         int       `json:"id"`
	Key        string    `json:"key"`
	Created_at time.Time `json:"created_at"`
}
