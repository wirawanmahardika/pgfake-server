package domain

import "time"

type Payment struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Fee   float64 `json:"fee"`
	Image string  `json:"image"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
