package models

type Message struct {
	Id       string   `json:"id"`
	Queue_id string   `json:"queue_id"`
	Content  string   `json:"content"`
	Next     *Message `json:"-"`
}
