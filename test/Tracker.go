package main

import "time"

type Tracker struct {
	Id    string
	Start *time.Time
	End   *time.Time
}
