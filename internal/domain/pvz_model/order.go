package pvzmodel

import "time"

type Order struct {
	ID         int        `db:"order_id"`
	UserID     int        `db:"user_id"`
	ExpiresAt  time.Time  `db:"expires_at"`
	Status     string     `db:"status"`
	Package    string     `db:"package"`
	Weight     float64    `db:"weight"`
	Price      float64    `db:"price"`
	IssuedAt   *time.Time `db:"issued_at"`
	ReturnedAt *time.Time `db:"returned_at"`
	CourierID  *string    `db:"courier_id"`
	CreatedAt  time.Time  `db:"created_at"`
	UpdatedAt  time.Time  `db:"updated_at"`
}
