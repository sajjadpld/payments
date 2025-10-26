package config

type Cache struct {
	DB       int    `mapstructure:"CACHE_DB"`
	Host     string `mapstructure:"CACHE_HOST"`
	Port     string `mapstructure:"CACHE_PORT"`
	Password string `mapstructure:"CACHE_PASSWORD"`
	Timeout  int    `mapstructure:"CACHE_TIMEOUT"`
}
