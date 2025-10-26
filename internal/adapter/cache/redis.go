package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/go-redis/redis/v8"
	"log"
	"payments/config"
	"payments/internal/adapter/locale"
	"payments/internal/adapter/registry"
	"time"
)

type cache struct {
	*redis.Client
	config config.Cache
	l      locale.ILocale
}

func New(registry registry.IRegistry, locale locale.ILocale) ICache {
	client := new(cache)
	registry.Parse(&client.config)
	client.l = locale

	client.Client = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", client.config.Host, client.config.Port),
		Password: client.config.Password,
		DB:       client.config.DB,
	})

	return client
}

func (c *cache) Init() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(c.config.Timeout)*time.Second)
	// call the cancel variable of the above context
	defer cancel()

	_, errConnect := c.Client.Ping(ctx).Result()
	if errConnect != nil {
		log.Panicf("%s: %s\n", c.l.Get("cache_conn_failure"), errConnect.Error())
	}
}

func (c *cache) C() *redis.Client {
	return c.Client
}

func (c *cache) Stop(ctx context.Context) {
	if err := c.Client.WithContext(ctx).Close(); err != nil {
		log.Printf("[cache] stop err %s", err)
	}

	log.Printf("[cache] redis stopped successfully")
}

func (c *cache) Store(key string, data interface{}, duration time.Duration) (err error) {
	bytes, err := json.Marshal(data)
	if err != nil {
		return err
	}

	if err = c.Client.Set(context.Background(), key, bytes, duration).Err(); err != nil {
		return err
	}

	return nil
}

func (c *cache) Exists(key string) bool {
	return c.Client.Exists(context.Background(), key).Val() == 1
}

func (c *cache) Get(key string) (b []byte, err error) {
	b, err = c.Client.Get(context.Background(), key).Bytes()
	if err != nil {
		return nil, err
	}

	return b, nil
}

func (c *cache) Delete(key string) error {
	return c.Client.Del(context.Background(), key).Err()
}
