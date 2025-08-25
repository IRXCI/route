package pvzmodel

import (
	"time"

	"github.com/google/uuid"
)

type Outbox struct {
	ID            uuid.UUID  `db:"id"`
	Payload       []byte     `db:"payload"`
	Status        string     `db:"status"`
	Error         *string    `db:"error"`
	CreatedAt     time.Time  `db:"created_at"`
	SentAt        *time.Time `db:"sent_at"`
	Attempts      int        `db:"attempts"`
	LastAttemptAt *time.Time `db:"last_attempt_at"`
}
