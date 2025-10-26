package repository

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"time"

	"payments/config"
	"payments/helper"
	"payments/internal/adapter/ledger"
	"payments/internal/adapter/locale"
	"payments/internal/adapter/orm"
	"payments/internal/adapter/orm/model"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/tigerbeetle/tigerbeetle-go/pkg/types"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const systemAccountID uint64 = 1

type (
	IAccountRepository interface {
		GetAccountByUserIdCurrency(ctx *gin.Context, userId uuid.UUID, currency string) (*model.Account, error)
		GetAccountByUUID(ctx *gin.Context, id uuid.UUID) (*model.Account, error)
		CreateAccount(ctx *gin.Context, userId uuid.UUID, currency string) (*model.Account, error)
		Deposit(ctx *gin.Context, accountId uuid.UUID, amount uint64, reference string) (*model.Account, error)
		Transactions(ctx *gin.Context, accountId uuid.UUID, limit int, after uint64) (result []*model.TransferRecord, err error)
		Transfer(ctx *gin.Context, fromAccountID, toAccountID uuid.UUID, amount uint64, reference string) (fromAccount, toAccount *model.Account, err error)
	}

	AccountRepository struct {
		BaseRepository
		service *config.Service
		l       locale.ILocale
		db      orm.ISql
		ledger  ledger.ILedger
	}
)

func NewAccountRepository(service *config.Service, l locale.ILocale, db orm.ISql, ledger ledger.ILedger) IAccountRepository {
	return &AccountRepository{service: service, l: l, db: db, ledger: ledger}
}

func (u *AccountRepository) GetAccountByUserIdCurrency(ctx *gin.Context, userId uuid.UUID, currency string) (res *model.Account, err error) {
	var account model.Account

	tx := u.db.C().WithContext(ctx)

	err = tx.Model(&model.User{}).First(&account, "user_id = ? AND currency = ?", userId, currency).Error

	if err != nil {
		return
	}

	res = &account

	return
}

func (u *AccountRepository) GetAccountByUUID(ctx *gin.Context, id uuid.UUID) (res *model.Account, err error) {
	var account model.Account

	tx := u.db.C().WithContext(ctx)

	err = tx.Model(&model.User{}).First(&account, "id = ?", id).Error

	if err != nil {
		return
	}

	res = &account

	return
}

func (u *AccountRepository) CreateAccount(ctx *gin.Context, userId uuid.UUID, currency string) (res *model.Account, err error) {
	account := model.Account{
		UserID:   userId,
		Currency: currency,
		Balance:  0,
	}

	tx := u.db.C().WithContext(ctx)

	if err = tx.Model(&model.User{}).
		Clauses(clause.Returning{}).
		Create(&account).Error; err != nil {
		return
	}

	res = &account

	return
}

func (u *AccountRepository) Deposit(ctx *gin.Context, accountId uuid.UUID, amount uint64, reference string) (account *model.Account, err error) {
	// 2. Database Transaction for Atomicity/Consistency
	err = u.db.C().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Pessimistic Lock: Prevents race conditions during balance update.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", accountId).
			First(&account).Error; err != nil {
			return err // Rollback on DB error
		}

		// Create TigerBeetle transfer
		ledgerAccountID := helper.UUIDToUint128(accountId)
		txID := helper.UUIDToUint128(uuid.New())
		tbTransfer := types.Transfer{
			ID:              txID,
			DebitAccountID:  types.ToUint128(systemAccountID), // Source: System Treasury (Asset account)
			CreditAccountID: ledgerAccountID,                  // Destination: User Account (Liability account)
			Ledger:          1,
			Code:            1001,
			Amount:          types.ToUint128(amount),
			Timestamp:       uint64(time.Now().Unix()),
		}

		// TB call must succeed first. If TB fails, the whole Postgres transaction rolls back.
		results, err := u.ledger.C().CreateTransfers([]types.Transfer{tbTransfer})
		if err != nil {
			return fmt.Errorf("tigerbeetle error: %w", err)
		}
		if len(results) > 0 {
			return fmt.Errorf("tigerbeetle failure: result code %v", results[0].Result)
		}

		// Update Postgres Balance
		account.Balance += amount
		if err := tx.Save(&account).Error; err != nil {
			return err // Rollback
		}

		return nil // Commit (TB entry and Postgres balance are now consistent)
	})
	return
}

func (u *AccountRepository) Transactions(ctx *gin.Context, accountId uuid.UUID, limit int, after uint64) (result []*model.TransferRecord, err error) {
	transfers, err := u.ledger.C().LookupTransfers([]types.Uint128{helper.UUIDToUint128(accountId)})
	if err != nil {
		return nil, fmt.Errorf("failed to lookup transfers: %w", err)
	}

	results := make([]*model.TransferRecord, 0, len(transfers))
	for _, tr := range transfers {
		id, _ := strconv.ParseUint(tr.ID.String(), 10, 64)
		debitAccountID, _ := strconv.ParseUint(tr.DebitAccountID.String(), 10, 64)
		creditAccountID, _ := strconv.ParseUint(tr.CreditAccountID.String(), 10, 64)
		amount, _ := strconv.ParseUint(tr.Amount.String(), 10, 64)

		results = append(results, &model.TransferRecord{
			ID:              id,
			DebitAccountID:  debitAccountID,
			CreditAccountID: creditAccountID,
			Amount:          amount,
			Code:            tr.Code,
			Ledger:          tr.Ledger,
			Timestamp:       tr.Timestamp,
		})
	}

	// Sort newest first (TigerBeetle doesn’t guarantee order)
	sort.Slice(results, func(i, j int) bool {
		return results[i].Timestamp > results[j].Timestamp
	})

	// Implement cursor pagination
	startIndex := 0
	if after != 0 {
		for i, r := range results {
			if r.ID == after {
				startIndex = i + 1
				break
			}
		}
	}

	endIndex := startIndex + limit
	if endIndex > len(results) {
		endIndex = len(results)
	}

	return results[startIndex:endIndex], nil
}

func (u *AccountRepository) Transfer(ctx *gin.Context, fromAccountID, toAccountID uuid.UUID, amount uint64, reference string) (fromAccount, toAccount *model.Account, err error) {
	// Idempotency check
	var count int64

	// Execute the count query
	result := u.db.C().Model(&model.Transfer{}).Where("reference = ?", reference).Count(&count)
	if result.Error != nil {
		err = result.Error
		return
	}

	if count > 0 {
		err = errors.New("reference already exists")
		return
	}

	tx := u.db.C().Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&fromAccount, "id = ?", fromAccountID).Error; err != nil {
		tx.Rollback()
		err = fmt.Errorf("sender account not found: %v", err)
		return
	}
	if err = tx.First(&toAccount, "id = ?", toAccountID).Error; err != nil {
		tx.Rollback()
		err = fmt.Errorf("receiver account not found: %v", err)
		return
	}

	if fromAccount.Balance < amount {
		tx.Rollback()
		err = errors.New("insufficient funds")
		return
	}

	// Create ledger transfer
	tbTransfer := types.Transfer{
		ID:              helper.UUIDToUint128(uuid.New()),
		DebitAccountID:  helper.UUIDToUint128(fromAccountID),
		CreditAccountID: helper.UUIDToUint128(toAccountID),
		Amount:          types.ToUint128(amount),
		Code:            200,
		Ledger:          1,
	}
	if _, err = u.ledger.C().CreateTransfers([]types.Transfer{tbTransfer}); err != nil {
		tx.Rollback()
		err = fmt.Errorf("ledger transfer failed: %v", err)
		return
	}

	// Update balances
	fromAccount.Balance -= amount
	toAccount.Balance += amount

	if err = tx.Save(&fromAccount).Error; err != nil {
		tx.Rollback()
		return
	}
	if err = tx.Save(&toAccount).Error; err != nil {
		tx.Rollback()
		return
	}

	// Record transfer
	newTransfer := &model.Transfer{
		FromAccountID: fromAccountID,
		ToAccountID:   toAccountID,
		Amount:        amount,
		Reference:     reference,
		Status:        "completed",
	}
	if err = tx.Create(newTransfer).Error; err != nil {
		tx.Rollback()
		return
	}

	// Commit transaction
	if err = tx.Commit().Error; err != nil {
		return
	}

	err = nil

	return
}
