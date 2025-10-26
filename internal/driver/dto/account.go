package dto

import (
	"strings"

	"github.com/google/uuid"
	"payments/internal/core/domain"
)

type CreateAccountReq struct {
	UserID   string `json:"user_id" binding:"required,uuid"`
	Currency string `json:"currency" binding:"required,oneof=USD EUR"`
}

func (r *CreateAccountReq) ToDomain() *domain.CreateAccountQry {
	param := domain.NewCreateAccountQry()

	param.UserID = uuid.MustParse(r.UserID)
	param.Currency = strings.ToUpper(r.Currency)

	return param
}

type CreateAccountResp struct {
	Id      string `json:"id"`
	Balance uint64 `json:"balance"`
}

func ToCreateAccountResp(src *domain.Account) *CreateAccountResp {
	return &CreateAccountResp{
		Id:      src.Id.String(),
		Balance: src.Balance,
	}
}

type AccountDepositURI struct {
	Id string `uri:"id" binding:"required,uuid" example:"8f4a1582-6a67-4d85-950b-2d17049c7385"`
}

type AccountDepositReq struct {
	Amount    uint64 `json:"amount" binding:"required,gt=0"`
	Reference string `json:"reference" binding:"required"` // Idempotency key
}

func (r *AccountDepositReq) ToDomain(accountId string) *domain.AccountDepositQry {
	param := domain.NewAccountDepositQry()

	param.AccountId = uuid.MustParse(accountId)
	param.Amount = r.Amount
	param.Reference = r.Reference

	return param
}

type AccountBalanceURI struct {
	Id string `uri:"id" binding:"required,uuid" example:"8f4a1582-6a67-4d85-950b-2d17049c7385"`
}

func (r *AccountBalanceURI) ToDomain(accountId string) *domain.AccountBalanceQry {
	param := domain.NewAccountBalanceQry()

	param.AccountId = uuid.MustParse(accountId)

	return param
}

type AccountBalanceResp struct {
	Balance   uint64 `json:"balance"`
	Timestamp int64  `json:"timestamp"`
}

func ToAccountBalanceResp(src *domain.Account, timestamp int64) *AccountBalanceResp {
	return &AccountBalanceResp{
		Balance:   src.Balance,
		Timestamp: timestamp,
	}
}

type AccountTransactionsURI struct {
	Id string `uri:"id" binding:"required,uuid" example:"8f4a1582-6a67-4d85-950b-2d17049c7385"`
}

type AccountTransactionsReq struct {
	Limit int    `from:"limit" binding:"required" example:"20"`
	After uint64 `form:"after" binding:"required" example:"20"`
}

func (r *AccountTransactionsReq) ToDomain(accountId string) *domain.AccountTransactionsQry {
	param := domain.NewAccountTransactionsQry()

	param.AccountId = uuid.MustParse(accountId)
	param.Limit = r.Limit
	param.After = r.After

	return param
}

type TransferRecordResp struct {
	ID              uint64 `json:"id"`
	DebitAccountID  uint64 `json:"debit_account_id"`
	CreditAccountID uint64 `json:"credit_account_id"`
	Amount          uint64 `json:"amount"`
	Code            uint16 `json:"code"`
	Ledger          uint32 `json:"ledger"`
	Timestamp       uint64 `json:"timestamp"`
}

func ToTransferRecordResp(src []*domain.TransferRecord) []*TransferRecordResp {
	if src == nil || len(src) == 0 {
		return nil
	}

	result := make([]*TransferRecordResp, len(src))
	for i, item := range src {
		result[i] = &TransferRecordResp{
			ID:              item.ID,
			DebitAccountID:  item.DebitAccountID,
			CreditAccountID: item.CreditAccountID,
			Amount:          item.Amount,
			Code:            item.Code,
			Ledger:          item.Ledger,
			Timestamp:       item.Timestamp,
		}
	}

	return result
}
