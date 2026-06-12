package models

type UserData struct {
	Name  string `json:"name"`
	Uid   string `json:"uid"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}
