package model

import (
	"time"

	"github.com/google/uuid"
)

type Transfer struct {
	ID            uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	FromAccountID uuid.UUID `gorm:"type:uuid;not null"`
	ToAccountID   uuid.UUID `gorm:"type:uuid;not null"`
	Amount        uint64    `gorm:"not null"`
	Reference     string    `gorm:"uniqueIndex;not null"`
	Status        string    `gorm:"type:varchar(50);not null;default:'completed'"`
	CreatedAt     time.Time `gorm:"autoCreateTime"`
}

func NewTransfer() *Transfer {
	return &Transfer{}
}

func (u *Transfer) Table() string {
	return "transfers"
}
