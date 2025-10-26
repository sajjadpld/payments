package app

import (
	"payments/internal/adapter/repository"
)

type Repositories struct {
	UserRepo    repository.IUserRepository
	AccountRepo repository.IAccountRepository
}

func (c *App) InitRepositories() {
	c.repo = new(Repositories)
	c.repo.UserRepo = repository.NewUserRepository(&c.config, c.locale, c.database)
	c.repo.AccountRepo = repository.NewAccountRepository(&c.config, c.locale, c.database, c.ledger)
}

func (c *App) GetRepositories() *Repositories {
	return c.repo
}
