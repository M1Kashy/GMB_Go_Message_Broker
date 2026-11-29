package models

import (
	"errors"
	"sync"
)

type Queue struct {
	Id    string
	First *Message
	Last  *Message
	Mutex sync.Mutex
}

func (q *Queue) Add(m Message) {

	q.Mutex.Lock()
	defer q.Mutex.Unlock()

	if q.First == nil {
		q.First = &m
		return
	} else if q.Last == nil {
		q.First.Next = &m
		q.Last = &m
		return
	}

	q.Last.Next = &m
	q.Last = &m

}

func (q *Queue) Get() (res *Message, err error) {

	q.Mutex.Lock()
	defer q.Mutex.Unlock()

	if q.First == nil {
		res = nil
		err = errors.New("Queue " + q.Id + " is empty!")
		return
	}

	res = q.First

	q.First = q.First.Next

	res.Next = nil

	if q.First == q.Last {
		q.Last = nil
	}

	err = nil
	return
}
