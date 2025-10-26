package helper

import (
	"unsafe"

	"github.com/google/uuid"
	"github.com/tigerbeetle/tigerbeetle-go/pkg/types"
)

// UUIDToUint128 converts a uuid.UUID to tigerbeetle-go's types.Uint128.
//
// This uses unsafe.Pointer to copy 16 bytes from the UUID into the
// underlying memory of types.Uint128. It relies on the fact that the
// TigerBeetle Uint128 is exactly 16 bytes (tb_uint128_t).
//
// Ensure CGO is enabled when building (CGO_ENABLED=1) and you are building
// on a supported platform (Linux/macos or WSL/Docker) as TigerBeetle SDK
// uses cgo.
func UUIDToUint128(id uuid.UUID) types.Uint128 {
	var tb types.Uint128
	pb := (*[16]byte)(unsafe.Pointer(&tb))
	copy(pb[:], id[:])
	return tb
}
