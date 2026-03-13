package domain

import "time"

type TimeEvent struct {
	EventType string
	Time      time.Time
}
