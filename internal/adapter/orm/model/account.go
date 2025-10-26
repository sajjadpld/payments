package model

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Account struct {
	gorm.Model
	ID       uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	UserID   uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	Currency string    `gorm:"size:3;not null" json:"currency"`
	// Balance is stored in the smallest currency unit (e.g., cents)
	Balance uint64 `gorm:"not null;default:0" json:"balance"`
}

func NewAccount() *Account {
	return &Account{}
}

func (u *Account) Table() string {
	return "accounts"
}

type TransferRecord struct {
	ID              uint64
	DebitAccountID  uint64
	CreditAccountID uint64
	Amount          uint64
	Code            uint16
	Ledger          uint32
	Timestamp       uint64
}
