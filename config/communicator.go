package config

type Communicator struct {
	CoreBaseUrl string `mapstructure:"COMMUNICATOR_CORE_BASE_URL"`
	Username    string `mapstructure:"COMMUNICATOR_USERNAME"`
	Password    string `mapstructure:"COMMUNICATOR_PASSWORD"`
}
