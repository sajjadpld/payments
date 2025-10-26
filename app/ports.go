package app

import (
	"payments/internal/core/port"
	"payments/internal/core/service"
)

type Ports struct {
	UserPort    port.IUserService
	AccountPort port.IAccountService
}

func (c *App) InitPorts() {
	c.port = new(Ports)
	c.port.UserPort = service.NewUserService(c.locale, c.logger, c.cache, c.database, c.repo.UserRepo)
	c.port.AccountPort = service.NewAccountService(c.locale, c.logger, c.cache, c.database, c.repo.AccountRepo, c.repo.UserRepo)
}
