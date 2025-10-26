package repository

import (
	"payments/internal/adapter/orm"
)

type BaseRepository struct {
	db orm.ISql
	// add providers here
}
