// Copyright (C) 2023, Ava Labs, Inc. All rights reserved.
// See the file LICENSE for licensing terms.

package controller

import (
	"context"

	"capnproto.org/go/capnp/v3"
	"github.com/ava-labs/avalanchego/ids"
	"github.com/ava-labs/avalanchego/trace"
	"github.com/ava-labs/avalanchego/utils/logging"
	"github.com/ava-labs/hypersdk/codec"
	"github.com/ava-labs/hypersdk/fees"
	seatshandler "github.com/hyperblaze-labs/capnproto-datastructure/capnproto/seat-tree-handler"
	seatschema "github.com/hyperblaze-labs/capnproto-datastructure/capnproto/seat-tree-schema"
	"github.com/hyperblaze-labs/hyperblaze/genesis"
	"github.com/hyperblaze-labs/hyperblaze/storage"
)

func (c *Controller) Genesis() *genesis.Genesis {
	return c.genesis
}

func (c *Controller) Logger() logging.Logger {
	return c.inner.Logger()
}

func (c *Controller) Tracer() trace.Tracer {
	return c.inner.Tracer()
}

func (c *Controller) GetTransaction(txID ids.ID) (bool, int64, bool, fees.Dimensions, uint64, error) {
	return c.txIndexer.GetTransaction(txID)
}

func (c *Controller) GetAssetFromState(
	ctx context.Context,
	asset ids.ID,
) (bool, []byte, uint8, []byte, uint64, codec.Address, error) {
	return storage.GetAssetFromState(ctx, c.inner.ReadState, asset)
}

func (c *Controller) GetBalanceFromState(
	ctx context.Context,
	addr codec.Address,
	asset ids.ID,
) (uint64, error) {
	return storage.GetBalanceFromState(ctx, c.inner.ReadState, addr, asset)
}

func (c *Controller) GetLockedFromState(
	ctx context.Context,
	addr codec.Address,
	asset ids.ID,
) (uint64, error) {
	return storage.GetLockedFromState(ctx, c.inner.ReadState, addr, asset)
}

func (c *Controller) GetOrderBookFromState(
	ctx context.Context,
	baseId ids.ID,
	quoteId ids.ID,
	side bool,
) (ids.ID, ids.ID, []byte, error) {
	return storage.GetOrderBookFromState(ctx, c.inner.ReadState, baseId, quoteId, side)
}

func (c *Controller) GetOrderBookOrderSequenceFromState(
	ctx context.Context,
	baseId ids.ID,
	quoteId ids.ID,
) (uint64, error) {
	return storage.GetOrderSequenceFromState(ctx, c.inner.ReadState, baseId, quoteId)
}

func (c *Controller) GetSeatsFromState(
	ctx context.Context,
	baseId ids.ID,
	quoteId ids.ID,
) (ids.ID, ids.ID, []byte, error) {
	return storage.GetSeatsFromState(ctx, c.inner.ReadState, baseId, quoteId)
}

func (c *Controller) GetSeatFromMemory(
	seats []byte,
	traderId int64,
) (int64, int64, int64, int64, int64, error) {

	msg, err := capnp.Unmarshal(seats)
	if err != nil {
		return 0, 0, 0, 0, 0, err
	}

	rootTree, err := seatschema.ReadRootTree(msg)
	if err != nil {
		return 0, 0, 0, 0, 0, err
	}

	traderSeat, err := seatshandler.SeatsGetSeat(rootTree, traderId)
	if err != nil {
		return 0, 0, 0, 0, 0, err
	}

	traderSeatValue, err := traderSeat.Value()
	if err != nil {
		return 0, 0, 0, 0, 0, err
	}

	return traderSeat.Key(), traderSeatValue.BasePending(), traderSeatValue.BaseLocked(), traderSeatValue.QuotePending(), traderSeatValue.QuoteLocked(), nil
}

/*func (c *Controller) Orders(pair string, limit int) []*orderbook.Order {
	return c.orderBooks[pair].Orders(pair, limit)
}
*/

func (c *Controller) GetOrderFromState(
	ctx context.Context,
	orderID ids.ID,
) (
	bool, // exists
	ids.ID, // in
	uint64, // inTick
	ids.ID, // out
	uint64, // outTick
	uint64, // remaining
	codec.Address, // owner
	bool, // filled
	codec.Address, // matched
	error,
) {
	return storage.GetOrderFromState(ctx, c.inner.ReadState, orderID)
}

func (c *Controller) GetLoanFromState(
	ctx context.Context,
	asset ids.ID,
	destination ids.ID,
) (uint64, error) {
	return storage.GetLoanFromState(ctx, c.inner.ReadState, asset, destination)
}
