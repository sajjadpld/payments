package config

type Ledger struct {
	Host string `mapstructure:"LEDGER_HOST"`
	Port string `mapstructure:"LEDGER_PORT"`
}
