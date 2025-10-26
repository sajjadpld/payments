package app

import (
	"log"
	"time"

	"payments/config"
	"payments/internal/adapter/cache"
	"payments/internal/adapter/ledger"
	"payments/internal/adapter/locale"
	"payments/internal/adapter/logger"
	"payments/internal/adapter/orm"
	"payments/internal/adapter/registry"

	"github.com/tigerbeetle/tigerbeetle-go/pkg/types"
)

func (c *App) InitClients() {
	c.initRegistry()
	c.initService()
	c.initLogger()
	c.initLocale()
	c.initDatabase()
	c.initCache()
	c.initLedger()
}

// Clients

func (c *App) initRegistry() {
	c.registry = registry.New()
	c.registry.Init()
}

func (c *App) GetRegistry() registry.IRegistry {
	return c.registry
}

func (c *App) initService() {
	c.registry.Parse(&c.config)

	location, err := time.LoadLocation(c.config.TimeZone)
	if err != nil {
		log.Fatal("[service] error loading timezone")
		return
	}

	time.Local = location
}

// GetConfig Service configs
func (c *App) GetConfig() *config.Service {
	return &c.config
}

func (c *App) initLocale() {
	c.locale = locale.New(c.registry)
	c.locale.Init()
}

func (c *App) GetLocale() locale.ILocale {
	return c.locale
}

func (c *App) initDatabase() {
	c.database = orm.New(c.registry, c.locale)
	c.database.Init()
	//c.database.Migrate(fmt.Sprintf("%s/database/psql", utils.Root()))
	//c.database.Seed() // it is recommended to handle the seeder with CMD
}

func (c *App) GetDB() orm.ISql {
	return c.database
}

func (c *App) initCache() {
	c.cache = cache.New(c.registry, c.locale)
	c.cache.Init()
}

func (c *App) GetCache() cache.ICache {
	return c.cache
}

func (c *App) initLedger() {
	c.ledger = ledger.New(c.registry)
	c.ledger.Init()

	accounts := []types.Account{
		{
			ID:     types.ToUint128(1),
			Ledger: 1,
			Code:   1001,
		},
	}

	_, err := c.ledger.C().CreateAccounts(accounts)
	if err != nil {
		log.Fatalf("[ledger] error creating accounts: %v", err)
	}
}

func (c *App) GetLedger() ledger.ILedger {
	return c.ledger
}

func (c *App) initLogger() {
	c.logger = logger.New(c.registry)
	c.logger.Init()
}

func (c *App) GetLogger() logger.ILogger {
	return c.logger
}
