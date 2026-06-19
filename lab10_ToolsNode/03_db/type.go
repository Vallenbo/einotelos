package main

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

type QueryUserParams struct {
	UserID int    `json:"user_id,omitempty"`
	Name   string `json:"name,omitempty"`
}
