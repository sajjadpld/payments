package domain

import (
	"github.com/google/uuid"
	"payments/internal/adapter/orm/model"
)

type Account struct {
	Id       uuid.UUID
	UserId   uuid.UUID
	Currency string
	Balance  uint64
}

func NewAccount() *Account {
	return &Account{}
}

func (d *Account) GetAccount() *Account {
	return d
}

// Mapping

func (d *Account) FromDB(src *model.Account) *Account {
	if src == nil {
		return nil
	}

	// base
	d.Id = src.ID
	d.UserId = src.UserID
	d.Currency = src.Currency
	d.Balance = src.Balance

	return d
}

type CreateAccountQry struct {
	UserID   uuid.UUID
	Currency string
}

func NewCreateAccountQry() *CreateAccountQry {
	return &CreateAccountQry{}
}

type AccountDepositQry struct {
	AccountId uuid.UUID
	Amount    uint64
	Reference string
}

func NewAccountDepositQry() *AccountDepositQry {
	return &AccountDepositQry{}
}

type AccountBalanceQry struct {
	AccountId uuid.UUID
}

func NewAccountBalanceQry() *AccountBalanceQry {
	return &AccountBalanceQry{}
}

type AccountTransactionsQry struct {
	AccountId uuid.UUID
	Limit     int
	After     uint64
}

func NewAccountTransactionsQry() *AccountTransactionsQry {
	return &AccountTransactionsQry{}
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

func NewTransferRecord() *TransferRecord {
	return &TransferRecord{}
}

func (d *TransferRecord) GetTransferRecord() *TransferRecord {
	return d
}

func (d *TransferRecord) FromDB(src *model.TransferRecord) *TransferRecord {
	if src == nil {
		return nil
	}

	d.ID = src.ID
	d.DebitAccountID = src.DebitAccountID
	d.CreditAccountID = src.CreditAccountID
	d.Amount = src.Amount
	d.Code = src.Code
	d.Ledger = src.Ledger
	d.Timestamp = src.Timestamp

	return d
}

func (d *TransferRecord) FromDBArray(src []*model.TransferRecord) []*TransferRecord {
	if src == nil || len(src) == 0 {
		return nil
	}

	result := make([]*TransferRecord, 0, len(src))
	for _, tr := range src {
		result = append(result, d.FromDB(tr))
	}

	return result
}

type TransferQry struct {
	FromAccountID uuid.UUID
	ToAccountID   uuid.UUID
	Amount        uint64
	Reference     string
}

func NewTransferQry() *TransferQry {
	return &TransferQry{}
}
