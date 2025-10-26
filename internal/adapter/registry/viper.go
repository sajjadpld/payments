package registry

import (
	"github.com/spf13/viper"
	"log"
	"payments/pkg/utils"
)

type registry struct {
	*viper.Viper
}

func New() IRegistry {
	return &registry{
		viper.New(),
	}
}

func (v *registry) Init() {
	v.AddConfigPath(utils.Root())
	v.SetConfigName(EnvFormat)
	v.SetConfigType(EnvMime)
	v.AutomaticEnv()

	err := v.ReadInConfig()
	if err != nil {
		log.Fatal("[registry] init failure: ", err)
	}
}

func (v *registry) Parse(item interface{}) {
	err := v.Unmarshal(&item)
	if err != nil {
		log.Fatal(err)
	}
}
