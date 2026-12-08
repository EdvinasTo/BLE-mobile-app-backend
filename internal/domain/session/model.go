package session

import "time"

type Session struct {
	ID        string
	StartedAt time.Time
	EndedAt   time.Time
	Source    string
}
