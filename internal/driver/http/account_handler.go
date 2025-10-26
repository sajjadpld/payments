package http

import (
	"payments/cmd/http/status"
	"payments/internal/adapter/locale"
	"payments/internal/adapter/logger"
	"payments/internal/core/port"
	"payments/internal/driver/dto"
	"payments/pkg/meta"

	"github.com/gin-gonic/gin"
)

type (
	IAccountHandler interface {
		CreateAccount(ctx *gin.Context)
		Deposit(ctx *gin.Context)
		Balance(ctx *gin.Context)
		Transactions(ctx *gin.Context)
	}

	AccountHandler struct {
		log        logger.ILogger
		l          locale.ILocale
		accountSrv port.IAccountService
	}
)

func NewAccountHandler(log logger.ILogger, l locale.ILocale, accountSrv port.IAccountService) IAccountHandler {
	return &AccountHandler{log: log, l: l, accountSrv: accountSrv}
}

// CreateAccount godoc
// @Summary Account Creation
// @Description Create new Account
// @Tags Account
// @Accept json
// @Produce json
// @Param x-api-key header string true "api key" default(sajjad_pouladvand_api_key)
// @Param Request body dto.CreateAccountReq true "Request"
// @Success 201 {object} meta.Response{data=dto.CreateAccountResp,error=nil}
// @Failure	400 {object} meta.Response{data=nil,error=error} "bad request"
// @Failure	404 {object} meta.Response{data=nil,error=error} "not found"
// @Failure	422 {object} meta.Response{data=nil,error=error} "invalid data"
// @Failure	500 {object} meta.Response{data=nil,error=error} "server error"
// @ID POST-accounts-create
// @Router /api/v1/accounts [post]
func (h *AccountHandler) CreateAccount(ctx *gin.Context) {
	var request dto.CreateAccountReq
	if err := ctx.ShouldBindJSON(&request); err != nil {
		meta.Resp(ctx, h.l).Status(status.Failed).Err(err).Json()
		return
	}

	params := request.ToDomain()

	res, err := h.accountSrv.CreateAccount(ctx, params)
	if err != nil {
		meta.Resp(ctx, h.l).ServiceErr(err).Json()
		return
	}

	meta.Resp(ctx, h.l).Data(dto.ToCreateAccountResp(res)).Status(status.Created).Json()
	return
}

// Deposit godoc
// @Summary Account Deposit
// @Description Deposit to Account
// @Tags Account
// @Accept json
// @Produce json
// @Param x-api-key header string true "api key" default(sajjad_pouladvand_api_key)
// @Param Request body dto.AccountDepositReq true "Request"
// @Param accountId path string true "account id"
// @Success 201 {object} meta.Response{data=nil,error=nil}
// @Failure	400 {object} meta.Response{data=nil,error=error} "bad request"
// @Failure	404 {object} meta.Response{data=nil,error=error} "not found"
// @Failure	422 {object} meta.Response{data=nil,error=error} "invalid data"
// @Failure	500 {object} meta.Response{data=nil,error=error} "server error"
// @ID POST-accounts-deposit
// @Router /api/v1/accounts/{accountId}/deposit [post]
func (h *AccountHandler) Deposit(ctx *gin.Context) {
	var requestUri dto.AccountDepositURI
	if err := ctx.ShouldBindUri(&requestUri); err != nil {
		meta.Resp(ctx, h.l).Status(status.Failed).Err(err).Json()
		return
	}

	var request dto.AccountDepositReq
	if err := ctx.ShouldBindJSON(&request); err != nil {
		meta.Resp(ctx, h.l).Status(status.Failed).Err(err).Json()
		return
	}

	params := request.ToDomain(requestUri.Id)

	err := h.accountSrv.Deposit(ctx, params)
	if err != nil {
		meta.Resp(ctx, h.l).ServiceErr(err).Json()
		return
	}

	meta.Resp(ctx, h.l).Status(status.Success).Json()
	return
}

// Balance godoc
// @Summary Account Balance
// @Description Get Account Balance
// @Tags Account
// @Accept json
// @Produce json
// @Param x-api-key header string true "api key" default(sajjad_pouladvand_api_key)
// @Param accountId path string true "account id"
// @Success 201 {object} meta.Response{data=dto.AccountBalanceResp,error=nil}
// @Failure	400 {object} meta.Response{data=nil,error=error} "bad request"
// @Failure	404 {object} meta.Response{data=nil,error=error} "not found"
// @Failure	422 {object} meta.Response{data=nil,error=error} "invalid data"
// @Failure	500 {object} meta.Response{data=nil,error=error} "server error"
// @ID POST-accounts-balance
// @Router /api/v1/accounts/{accountId}/balance [get]
func (h *AccountHandler) Balance(ctx *gin.Context) {
	var requestUri dto.AccountBalanceURI
	if err := ctx.ShouldBindUri(&requestUri); err != nil {
		meta.Resp(ctx, h.l).Status(status.Failed).Err(err).Json()
		return
	}

	params := requestUri.ToDomain(requestUri.Id)

	account, timestamp, err := h.accountSrv.Balance(ctx, params)
	if err != nil {
		meta.Resp(ctx, h.l).ServiceErr(err).Json()
		return
	}

	meta.Resp(ctx, h.l).Data(dto.ToAccountBalanceResp(account, timestamp)).Status(status.Success).Json()
	return
}

// Transactions godoc
// @Summary Account Transactions
// @Description Get Account Transactions
// @Tags Account
// @Accept json
// @Produce json
// @Param x-api-key header string true "api key" default(sajjad_pouladvand_api_key)
// @Param limit query string false "limit"
// @Param after query string false "after"
// @Param accountId path string true "account id"
// @Success 201 {object} meta.Response{data=dto.TransferRecordResp,error=nil}
// @Failure	400 {object} meta.Response{data=nil,error=error} "bad request"
// @Failure	404 {object} meta.Response{data=nil,error=error} "not found"
// @Failure	422 {object} meta.Response{data=nil,error=error} "invalid data"
// @Failure	500 {object} meta.Response{data=nil,error=error} "server error"
// @ID POST-accounts-transactions
// @Router /api/v1/accounts/{accountId}/transactions [get]
func (h *AccountHandler) Transactions(ctx *gin.Context) {
	var requestUri dto.AccountTransactionsURI
	if err := ctx.ShouldBindUri(&requestUri); err != nil {
		meta.Resp(ctx, h.l).Status(status.Failed).Err(err).Json()
		return
	}

	var query dto.AccountTransactionsReq
	if err := ctx.ShouldBindQuery(&query); err != nil {
		meta.Resp(ctx, h.l).Status(status.Failed).Err(err).Json()
		return
	}

	params := query.ToDomain(requestUri.Id)

	result, err := h.accountSrv.Transactions(ctx, params)
	if err != nil {
		meta.Resp(ctx, h.l).ServiceErr(err).Json()
		return
	}

	meta.Resp(ctx, h.l).Data(dto.ToTransferRecordResp(result)).Status(status.Success).Json()
	return
}
