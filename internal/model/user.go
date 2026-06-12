package model

type User struct {
    ID           int `json:"id"`
    Email        string `json:"email"`
    PasswordHash string	`json:"-"`
}

type RegisterRequest struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
    Password string `json:"password"`
}
