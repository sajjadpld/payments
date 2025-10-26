package port

import (
	"github.com/gin-gonic/gin"
	"payments/internal/core/domain"
	"payments/pkg/meta"
)

type IUserService interface {
	CreateUser(ctx *gin.Context, qry *domain.CreateUserQry) (user *domain.User, err *meta.Error)
}
