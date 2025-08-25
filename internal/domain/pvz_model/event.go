package pvzmodel

import "time"

type Event struct {
	EventID   string    `json:"event_id"`
	EventType string    `json:"event_type"`
	Timestamp time.Time `json:"timestamp"`
	Actor     struct {
		Type string `json:"type"`
		ID   int    `json:"id"`
	} `json:"actor"`
	Order struct {
		ID     int    `json:"id"`
		UserID string `json:"user_id"`
		Status string `json:"status"`
	} `json:"order"`
	Source string `json:"source"`
}
