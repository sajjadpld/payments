package main

import (
	"github.com/spf13/cobra"
	"log"
)

func main() {
	if err := cmd.Execute(); err != nil {
		log.Fatalf("[cmd] err: %s", err)
	}
}

var cmd = &cobra.Command{
	Short: "Init Service",
	Run: func(cmd *cobra.Command, args []string) {
		log.Println("[cmd] root command handshake")
	},
}

func init() {
	cmd.AddCommand(apiMigrator)
	//cmd.AddCommand(dbMigrate)
}
