package app

import (
	"payments/config"
	"payments/internal/adapter/cache"
	"payments/internal/adapter/ledger"
	"payments/internal/adapter/locale"
	"payments/internal/adapter/logger"
	"payments/internal/adapter/orm"
	"payments/internal/adapter/registry"
)

// App Dependency Injection
type App struct {
	config       config.Service
	swagger      config.Swagger
	registry     registry.IRegistry
	logger       logger.ILogger
	locale       locale.ILocale
	database     orm.ISql
	cache        cache.ICache
	ledger       ledger.ILedger
	repo         *Repositories
	port         *Ports
	httpHandlers *HttpHandlers
	//grpcHandlers *grpcHandlers
	// todo: add providers here
}

func New() *App {
	return &App{}
}

func (c *App) Init() {
	//Note: do not change the init priorities
	c.InitClients()
	c.InitProviders()
	c.InitRepositories()
	c.InitPorts()
	c.InitHandlers()
}
