package port

import (
	"github.com/gin-gonic/gin"
	"payments/internal/core/domain"
	"payments/pkg/meta"
)

type IAccountService interface {
	CreateAccount(ctx *gin.Context, qry *domain.CreateAccountQry) (account *domain.Account, err *meta.Error)
	Deposit(ctx *gin.Context, qry *domain.AccountDepositQry) (err *meta.Error)
	Balance(ctx *gin.Context, qry *domain.AccountBalanceQry) (account *domain.Account, timestamp int64, err *meta.Error)
	Transactions(ctx *gin.Context, qry *domain.AccountTransactionsQry) (result []*domain.TransferRecord, err *meta.Error)
	Transfer(ctx *gin.Context, qry *domain.TransferQry) (err *meta.Error)
}
