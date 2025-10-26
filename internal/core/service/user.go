package service

import (
	"errors"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"payments/cmd/http/status"
	"payments/internal/adapter/cache"
	"payments/internal/adapter/locale"
	"payments/internal/adapter/logger"
	"payments/internal/adapter/orm"
	"payments/internal/adapter/repository"
	"payments/internal/core/domain"
	"payments/internal/core/port"
	"payments/pkg/meta"
)

type UserService struct {
	l        locale.ILocale
	log      logger.ILogger
	cache    cache.ICache
	db       orm.ISql
	userRepo repository.IUserRepository
}

func NewUserService(
	l locale.ILocale, log logger.ILogger, cache cache.ICache,
	db orm.ISql, userRepo repository.IUserRepository,
) port.IUserService {
	return &UserService{l: l, log: log, cache: cache, db: db, userRepo: userRepo}
}

func (es *UserService) CreateUser(ctx *gin.Context, qry *domain.CreateUserQry) (res *domain.User, err *meta.Error) {
	// get user by email
	user, txErr := es.userRepo.GetUserByEmail(ctx, qry.Email)
	if txErr != nil {
		if !errors.Is(txErr, gorm.ErrRecordNotFound) {
			err = meta.ServiceErr(status.Failed, txErr)
			es.log.C().Error("user", "srv", zap.Error(txErr))
			return
		}
	}

	// if user exists, return error
	if user != nil {
		err = meta.ServiceErr(status.UserExist, txErr)
		es.log.C().Error("user", "srv", zap.Error(txErr))
		return
	}

	user, txErr = es.userRepo.CreateUser(ctx, qry.Name, qry.Email)
	if txErr != nil {
		err = meta.ServiceErr(status.Failed, txErr)
		es.log.C().Error("user", "srv", zap.Error(txErr))
		return
	}

	res = domain.NewUser().FromDB(user)

	return
}
