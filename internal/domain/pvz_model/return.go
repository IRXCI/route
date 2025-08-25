package pvzmodel

import "time"

type Return struct {
	ID         int       `db:"id"`
	OrderID    int       `db:"order_id"`
	UserID     int       `db:"user_id"`
	ReturnedAt time.Time `db:"returned_at"`
}
