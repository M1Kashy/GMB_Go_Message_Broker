package models

type Message struct {
	Id       string   `json:"-"`
	Queue_id string   `json:"queue_id"`
	Content  string   `json:"content"`
	Next     *Message `json:"-"`
}
