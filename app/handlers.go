package app

import "payments/internal/driver/http"

type HttpHandlers struct {
	UserHandler     http.IUserHandler
	AccountHandler  http.IAccountHandler
	TransferHandler http.ITransferHandler
}

func (c *App) InitHandlers() {
	c.httpHandlers = new(HttpHandlers)
	c.httpHandlers.UserHandler = http.NewUserHandler(c.logger, c.locale, c.port.UserPort)
	c.httpHandlers.AccountHandler = http.NewAccountHandler(c.logger, c.locale, c.port.AccountPort)
	c.httpHandlers.TransferHandler = http.NewTransferHandler(c.logger, c.locale, c.port.AccountPort)
}

func (c *App) GetHttpHandlers() *HttpHandlers {
	return c.httpHandlers
}
