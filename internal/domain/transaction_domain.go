package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Transaction struct {
	ID                string    `gorm:"primaryKey;type:text" json:"id"`
	UserID            string    `gorm:"type:text;not null" json:"user_id"`
	PaymentID         *string   `gorm:"type:text" json:"payment_id"` // Menggunakan pointer agar bisa bernilai NULL saat inisiasi
	OrderID           string    `gorm:"type:text;not null" json:"order_id"`
	GrossAmount       float64   `gorm:"type:real;not null" json:"gross_amount"`
	TransactionStatus string    `gorm:"type:text;not null;default:'PENDING'" json:"transaction_status"`
	CallbackUrl       string    `gorm:"type:text;not null" json:"callback_url"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`

	// Relasi Belongs-To ke User dan Payment
	User    User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Payment *Payment `gorm:"foreignKey:PaymentID" json:"payment,omitempty"`
}

func (t *Transaction) BeforeCreate(tx *gorm.DB) (err error) {
	t.ID = uuid.NewString()
	return
}
