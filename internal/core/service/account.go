package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"payments/cmd/http/status"
	"payments/internal/adapter/cache"
	"payments/internal/adapter/locale"
	"payments/internal/adapter/logger"
	"payments/internal/adapter/orm"
	"payments/internal/adapter/repository"
	"payments/internal/core/domain"
	"payments/internal/core/port"
	"payments/pkg/meta"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type accountCache struct {
	Id        string
	UserId    string
	Currency  string
	Balance   uint64
	Timestamp int64
}

type AccountService struct {
	l           locale.ILocale
	log         logger.ILogger
	cache       cache.ICache
	db          orm.ISql
	accountRepo repository.IAccountRepository
	userRepo    repository.IUserRepository
}

func NewAccountService(
	l locale.ILocale, log logger.ILogger, cache cache.ICache,
	db orm.ISql, accountRepo repository.IAccountRepository, userRepo repository.IUserRepository,
) port.IAccountService {
	return &AccountService{l: l, log: log, cache: cache, db: db, accountRepo: accountRepo, userRepo: userRepo}
}

func (es *AccountService) CreateAccount(ctx *gin.Context, qry *domain.CreateAccountQry) (res *domain.Account, err *meta.Error) {
	// get user by id
	_, txErr := es.userRepo.GetUserByUUID(ctx, &qry.UserID)
	if txErr != nil {
		if errors.Is(txErr, gorm.ErrRecordNotFound) {
			err = meta.ServiceErr(status.NotFound, txErr)
			es.log.C().Error("account", "srv", zap.Error(txErr))
			return
		} else {
			err = meta.ServiceErr(status.Failed, txErr)
			es.log.C().Error("account", "srv", zap.Error(txErr))
			return
		}
	}

	account, txErr := es.accountRepo.GetAccountByUserIdCurrency(ctx, qry.UserID, qry.Currency)
	if txErr != nil {
		if !errors.Is(txErr, gorm.ErrRecordNotFound) {
			err = meta.ServiceErr(status.NotFound, txErr)
			es.log.C().Error("account", "srv", zap.Error(txErr))
			return
		}
	}

	if account != nil {
		err = meta.ServiceErr(status.UserExist, txErr)
		es.log.C().Error("account", "srv", zap.Error(txErr))
		return
	}

	account, txErr = es.accountRepo.CreateAccount(ctx, qry.UserID, qry.Currency)
	if txErr != nil {
		err = meta.ServiceErr(status.Failed, txErr)
		es.log.C().Error("user", "srv", zap.Error(txErr))
		return
	}

	res = domain.NewAccount().FromDB(account)

	return
}

func (es *AccountService) Deposit(ctx *gin.Context, qry *domain.AccountDepositQry) (err *meta.Error) {
	_, txErr := es.accountRepo.GetAccountByUUID(ctx, qry.AccountId)
	if txErr != nil {
		if errors.Is(txErr, gorm.ErrRecordNotFound) {
			err = meta.ServiceErr(status.NotFound, txErr)
			es.log.C().Error("account", "srv", zap.Error(txErr))
			return
		} else {
			err = meta.ServiceErr(status.Failed, txErr)
			es.log.C().Error("account", "srv", zap.Error(txErr))
			return
		}
	}

	// 1. Idempotency Check using Redis
	key := fmt.Sprintf("idempotency:deposit:%s", qry.Reference)

	exists := es.cache.Exists(key)
	if exists {
		txErr := errors.New("account has been deposited already")
		err = meta.ServiceErr(status.Conflict, txErr)
		es.log.C().Error("account", "srv", zap.Error(txErr))
		return
	}

	txErr = es.cache.Store(key, qry.AccountId.String(), 30*time.Minute)
	if txErr != nil {
		err = meta.ServiceErr(status.Failed, txErr)
		es.log.C().Error("account", "srv", zap.Error(txErr))
		return
	}

	accountModel, txErr := es.accountRepo.Deposit(ctx, qry.AccountId, qry.Amount, qry.Reference)
	if txErr != nil {
		_ = es.cache.Delete(key)

		err = meta.ServiceErr(status.Failed, txErr)
		es.log.C().Error("account", "srv", zap.Error(txErr))
		return
	}

	account := domain.NewAccount().FromDB(accountModel)
	es.createBalanceCache(account, time.Now().Unix())

	return
}

func (es *AccountService) Balance(ctx *gin.Context, qry *domain.AccountBalanceQry) (account *domain.Account, timestamp int64, err *meta.Error) {
	cacheKey := fmt.Sprintf("balance:%s", qry.AccountId.String())

	cacheByte, txErr := es.cache.Get(cacheKey)
	if txErr == nil {
		cacheAccount := accountCache{}
		if txErr = json.Unmarshal(cacheByte, &cacheAccount); txErr == nil {
			account = domain.NewAccount()
			account.Id = uuid.MustParse(cacheAccount.Id)
			account.UserId = uuid.MustParse(cacheAccount.UserId)
			account.Currency = cacheAccount.Currency
			account.Balance = cacheAccount.Balance
			timestamp = cacheAccount.Timestamp

			return
		}
	}

	accountModel, txErr := es.accountRepo.GetAccountByUUID(ctx, qry.AccountId)
	if txErr != nil {
		if errors.Is(txErr, gorm.ErrRecordNotFound) {
			err = meta.ServiceErr(status.NotFound, txErr)
			es.log.C().Error("account", "srv", zap.Error(txErr))
			return
		} else {
			err = meta.ServiceErr(status.Failed, txErr)
			es.log.C().Error("account", "srv", zap.Error(txErr))
			return
		}
	}

	timestamp = time.Now().Unix()

	account = domain.NewAccount().FromDB(accountModel)

	err = es.createBalanceCache(account, timestamp)

	return
}

func (es *AccountService) Transactions(ctx *gin.Context, qry *domain.AccountTransactionsQry) (result []*domain.TransferRecord, err *meta.Error) {
	transactions, txErr := es.accountRepo.Transactions(ctx, qry.AccountId, qry.Limit, qry.After)
	if txErr != nil {
		err = meta.ServiceErr(status.Failed, txErr)
		es.log.C().Error("account", "srv", zap.Error(txErr))
		return
	}

	result = domain.NewTransferRecord().FromDBArray(transactions)

	return
}

func (es *AccountService) Transfer(ctx *gin.Context, qry *domain.TransferQry) (err *meta.Error) {
	fromAccountModel, toAccountModel, txErr := es.accountRepo.Transfer(ctx, qry.FromAccountID, qry.ToAccountID, qry.Amount, qry.Reference)
	if txErr != nil {
		err = meta.ServiceErr(status.Failed, txErr)
		es.log.C().Error("account", "srv", zap.Error(txErr))
		return
	}

	timestamp := time.Now().Unix()

	fromAccount := domain.NewAccount().FromDB(fromAccountModel)
	toAccount := domain.NewAccount().FromDB(toAccountModel)

	err = es.createBalanceCache(fromAccount, timestamp)
	err = es.createBalanceCache(toAccount, timestamp)

	return
}

func (es *AccountService) createBalanceCache(account *domain.Account, timestamp int64) (err *meta.Error) {
	cacheKey := fmt.Sprintf("balance:%s", account.Id.String())

	cacheAccount := accountCache{}
	cacheAccount.Id = account.Id.String()
	cacheAccount.UserId = account.UserId.String()
	cacheAccount.Currency = account.Currency
	cacheAccount.Balance = account.Balance
	cacheAccount.Timestamp = timestamp

	txErr := es.cache.Store(cacheKey, cacheAccount, 30*time.Second)
	if txErr != nil {
		err = meta.ServiceErr(status.Failed, txErr)
		es.log.C().Error("account", "srv", zap.Error(txErr))
		return
	}

	return
}
