// Copyright (C) 2023, Ava Labs, Inc. All rights reserved.
// See the file LICENSE for licensing terms.

package rpc

import (
	"context"

	"github.com/ava-labs/avalanchego/ids"
	"github.com/ava-labs/avalanchego/trace"
	"github.com/ava-labs/hypersdk/codec"
	"github.com/ava-labs/hypersdk/fees"
	"github.com/hyperblaze-labs/hyperblaze/genesis"
)

type Controller interface {
	Genesis() *genesis.Genesis
	Tracer() trace.Tracer
	GetTransaction(ids.ID) (bool, int64, bool, fees.Dimensions, uint64, error)
	GetAssetFromState(context.Context, ids.ID) (bool, []byte, uint8, []byte, uint64, codec.Address, error)
	GetBalanceFromState(context.Context, codec.Address, ids.ID) (uint64, error)
	GetOrderBookFromState(context.Context, ids.ID, ids.ID, bool) (ids.ID, ids.ID, []byte, error)
	GetSeatsFromState(context.Context, ids.ID, ids.ID) (ids.ID, ids.ID, []byte, error)
	GetLockedFromState(context.Context, codec.Address, ids.ID) (uint64, error)
	GetLoanFromState(context.Context, ids.ID, ids.ID) (uint64, error)
	GetOrderBookOrderSequenceFromState(context.Context, ids.ID, ids.ID) (uint64, error)

	GetSeatFromMemory([]byte, int64) (int64, int64, int64, int64, int64, error)
}
