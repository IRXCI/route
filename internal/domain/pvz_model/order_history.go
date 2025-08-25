package pvzmodel

import "time"

type OrderHistory struct {
	ID        int       `db:"id"`
	OrderID   int       `db:"order_id"`
	Status    string    `db:"status"`
	Timestamp time.Time `db:"created_at"`
}
