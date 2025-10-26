package config

type Service struct {
	Env         string `mapstructure:"APP_ENV"`
	Name        string `mapstructure:"APP_NAME"`
	Debug       bool   `mapstructure:"APP_DEBUG"`
	TimeZone    string `mapstructure:"APP_TIMEZONE"`
	StopTimeout uint   `mapstructure:"APP_STOP_TIMEOUT"`
}
