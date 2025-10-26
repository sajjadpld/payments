package ledger

import (
	"fmt"
	"log"

	tigerbeetle_go "github.com/tigerbeetle/tigerbeetle-go"
	"github.com/tigerbeetle/tigerbeetle-go/pkg/types"
	"payments/config"
	"payments/internal/adapter/registry"
)

// Define your Cluster ID. In simple setups, this is often set to 0, 1, or a specific value.
// It MUST be the same ID used when starting the TigerBeetle server instance.
const ClusterID = 0

type ledger struct {
	config config.Ledger
	client tigerbeetle_go.Client
}

func New(registry registry.IRegistry) ILedger {
	database := new(ledger)
	registry.Parse(&database.config)

	return database
}

func (l *ledger) Init() {
	addresses := []string{fmt.Sprintf("%s:%s", l.config.Host, l.config.Port)}

	// Convert the constant Cluster ID (0) into the required types.Uint128 format.
	clusterUint128 := types.ToUint128(ClusterID)

	tbClient, err := tigerbeetle_go.NewClient(
		clusterUint128,
		addresses,
	)

	if err != nil {
		log.Fatalf("[ledger] connect err: %s", err)
	}

	l.client = tbClient
}

func (l *ledger) C() tigerbeetle_go.Client {
	return l.client
}

func (l *ledger) Stop() {
	l.client.Close()

	log.Printf("[ledger] Ledger stopped successfully")
}
