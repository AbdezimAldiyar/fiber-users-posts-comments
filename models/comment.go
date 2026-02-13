package models

type Comments struct {
	ID      int    `json:"id"`
	Comment string `json:"comment"`
	UserID  int    `json:"user_id"`
	PostID  int    `json:"post_id"`
}
