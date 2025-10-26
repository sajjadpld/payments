package main

import (
	"fmt"
	"github.com/spf13/cobra"
	"log"
	"payments/internal/adapter/locale"
	"payments/internal/adapter/orm"
	"payments/internal/adapter/registry"
	"payments/pkg/utils"
)

var dbMigrate = &cobra.Command{
	Use:   "db:migrate",
	Short: "migrate latest queries",
	Run: func(cmd *cobra.Command, args []string) {
		utils.Preload()

		log.Printf("[cmd][db] migrating...")
		defer log.Printf("[cmd][db] migrated")

		reg := registry.New()
		reg.Init()

		l := locale.New(reg)
		l.Init()

		db := orm.New(reg, l)
		db.Init()
		db.Migrate(fmt.Sprintf("%s/database/psql", utils.Root()))
		db.Stop()
	},
}
