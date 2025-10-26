package repository

import (
	"payments/config"
	"payments/internal/adapter/locale"
	"payments/internal/adapter/orm"
	"payments/internal/adapter/orm/model"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm/clause"
)

type (
	IUserRepository interface {
		GetUserByEmail(ctx *gin.Context, email string) (*model.User, error)
		CreateUser(ctx *gin.Context, name, email string) (*model.User, error)
		GetUserByUUID(ctx *gin.Context, id *uuid.UUID) (*model.User, error)
	}

	UserRepository struct {
		BaseRepository
		service *config.Service
		l       locale.ILocale
		db      orm.ISql
	}
)

func NewUserRepository(service *config.Service, l locale.ILocale, db orm.ISql) IUserRepository {
	return &UserRepository{service: service, l: l, db: db}
}

func (u *UserRepository) GetUserByEmail(ctx *gin.Context, email string) (res *model.User, err error) {
	var user model.User

	tx := u.db.C().WithContext(ctx)

	err = tx.Model(&model.User{}).First(&user, "email = ?", email).Error

	if err != nil {
		return
	}

	res = &user

	return
}

func (u *UserRepository) CreateUser(ctx *gin.Context, name, email string) (res *model.User, err error) {
	user := model.User{
		Name:  name,
		Email: email,
	}

	tx := u.db.C().WithContext(ctx)

	if err = tx.Model(&model.User{}).
		Clauses(clause.Returning{}).
		Create(&user).Error; err != nil {
		return
	}

	res = &user

	return
}

func (u *UserRepository) GetUserByUUID(ctx *gin.Context, id *uuid.UUID) (res *model.User, err error) {
	var user model.User

	tx := u.db.C().WithContext(ctx)

	err = tx.Model(&model.User{}).First(&user, "uuid = ?", id).Error
	if err != nil {
		return
	}

	res = &user

	return
}
