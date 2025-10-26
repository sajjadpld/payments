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
	ITransferHandler interface {
		Transfer(ctx *gin.Context)
	}

	TransferHandler struct {
		log        logger.ILogger
		l          locale.ILocale
		accountSrv port.IAccountService
	}
)

func NewTransferHandler(log logger.ILogger, l locale.ILocale, accountSrv port.IAccountService) ITransferHandler {
	return &TransferHandler{log: log, l: l, accountSrv: accountSrv}
}

// Transfer godoc
// @Summary transfer
// @Description transfer an amount between two accounts
// @Tags Transfer
// @Accept json
// @Produce json
// @Param x-api-key header string true "api key" default(sajjad_pouladvand_api_key)
// @Param Request body dto.TransferReq true "Request"
// @Success 201 {object} meta.Response{data=nil,error=nil}
// @Failure	400 {object} meta.Response{data=nil,error=error} "bad request"
// @Failure	404 {object} meta.Response{data=nil,error=error} "not found"
// @Failure	422 {object} meta.Response{data=nil,error=error} "invalid data"
// @Failure	500 {object} meta.Response{data=nil,error=error} "server error"
// @ID POST-crm-transfer-google-reservation
// @Router /api/v1/transfer [post]
func (h *TransferHandler) Transfer(ctx *gin.Context) {
	var request dto.TransferReq
	if err := ctx.ShouldBindJSON(&request); err != nil {
		meta.Resp(ctx, h.l).Status(status.Failed).Err(err).Json()
		return
	}

	params := request.ToDomain()

	err := h.accountSrv.Transfer(ctx, params)
	if err != nil {
		meta.Resp(ctx, h.l).ServiceErr(err).Json()
		return
	}

	meta.Resp(ctx, h.l).Status(status.Created).Json()
	return
}
