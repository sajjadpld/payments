package orm

import "gorm.io/gorm"

type (
	// Query this custom type is defined to be adaptable
	//to handle any other sql driver
	Query *gorm.DB

	SeederItem struct {
		Dependency interface{}   // the module entity instance, ex. : domain.User{}
		Data       []interface{} // the domain mocked data, base on the related struct
	}

	ISql interface {
		ISqlGeneric
		ISqlTx
	}

	ISqlGeneric interface {
		Init()
		C() *gorm.DB
		Migrate(path string)
		Seed(items []SeederItem)
		Stop()
	}

	ISqlTx interface {
		Begin()
		Commit() error
		Rollback() error
		// Resolve commit or rollback transaction by getting the error
		Resolve(dbErr error) error
	}
)
