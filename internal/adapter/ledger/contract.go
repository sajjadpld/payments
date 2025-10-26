package ledger

import (
	tigerbeetle_go "github.com/tigerbeetle/tigerbeetle-go"
)

type ILedger interface {
	Init()
	C() tigerbeetle_go.Client
	Stop()
}
