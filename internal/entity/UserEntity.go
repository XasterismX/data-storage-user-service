package entity

type UserEntity struct {
	Id       int64  `json:"id"`
	Email    string `json:"username"`
	Password string `json:"password"`
}
