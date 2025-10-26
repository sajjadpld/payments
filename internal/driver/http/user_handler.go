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
	IUserHandler interface {
		CreateUser(ctx *gin.Context)
	}

	UserHandler struct {
		log     logger.ILogger
		l       locale.ILocale
		userSrv port.IUserService
	}
)

func NewUserHandler(log logger.ILogger, l locale.ILocale, userSrv port.IUserService) IUserHandler {
	return &UserHandler{log: log, l: l, userSrv: userSrv}
}

// CreateUser godoc
// @Summary User Creation
// @Description Create new User
// @Tags User
// @Accept json
// @Produce json
// @Param x-api-key header string true "api key" default(sajjad_pouladvand_api_key)
// @Param Request body dto.CreateUserReq true "Request"
// @Success 201 {object} meta.Response{data=dto.CreateUserResp,error=nil}
// @Failure	400 {object} meta.Response{data=nil,error=error} "bad request"
// @Failure	404 {object} meta.Response{data=nil,error=error} "not found"
// @Failure	422 {object} meta.Response{data=nil,error=error} "invalid data"
// @Failure	500 {object} meta.Response{data=nil,error=error} "server error"
// @ID POST-users-create
// @Router /api/v1/users [post]
func (h *UserHandler) CreateUser(ctx *gin.Context) {
	var request dto.CreateUserReq
	if err := ctx.ShouldBindJSON(&request); err != nil {
		meta.Resp(ctx, h.l).Status(status.Failed).Err(err).Json()
		return
	}

	params := request.ToDomain()

	res, err := h.userSrv.CreateUser(ctx, params)
	if err != nil {
		meta.Resp(ctx, h.l).ServiceErr(err).Json()
		return
	}

	meta.Resp(ctx, h.l).Data(dto.ToCreateUserResp(res)).Status(status.Created).Json()
	return
}
