package dto

import (
	"github.com/google/uuid"
	"payments/internal/core/domain"
)

type TransferReq struct {
	FromAccountID string `json:"from_account_id" binding:"required,uuid"`
	ToAccountID   string `json:"to_account_id" binding:"required,uuid"`
	Amount        uint64 `json:"amount" binding:"required,gt=0"`
	Reference     string `json:"reference" binding:"required"`
}

func (r *TransferReq) ToDomain() *domain.TransferQry {
	param := domain.NewTransferQry()

	param.FromAccountID = uuid.MustParse(r.FromAccountID)
	param.ToAccountID = uuid.MustParse(r.ToAccountID)
	param.Amount = r.Amount
	param.Reference = r.Reference

	return param
}
