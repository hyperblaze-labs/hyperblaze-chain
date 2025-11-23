// Copyright (C) 2023, Ava Labs, Inc. All rights reserved.
// See the file LICENSE for licensing terms.

package actions

import (
	"context"

	"github.com/ava-labs/avalanchego/ids"
	"github.com/ava-labs/hypersdk/chain"
	"github.com/ava-labs/hypersdk/codec"
	"github.com/ava-labs/hypersdk/consts"
	orderbook "github.com/hyperblaze-labs/capnproto-datastructure/capnproto/orderbook-tree-handler"
	seats "github.com/hyperblaze-labs/capnproto-datastructure/capnproto/seat-tree-handler"

	"github.com/hyperblaze-labs/hyperblaze/storage"

	"github.com/ava-labs/hypersdk/state"
)

var _ chain.Action = (*CreateOrderBook)(nil)

type CreateOrderBook struct {
	BaseId    ids.ID `json:"baseId"`
	QuoteId   ids.ID `json:"quoteId"`
	SeatsSize uint64 `json:"seatsSize"`
	BookSize  uint64 `json:"bookSize"`
}

func (*CreateOrderBook) GetTypeID() uint8 {
	return createOrderBookID
}

func (c *CreateOrderBook) StateKeys(actor codec.Address, txID ids.ID) state.Keys {
	return state.Keys{
		string(storage.BookKey(c.BaseId, c.QuoteId, true)):        state.All,
		string(storage.BookKey(c.BaseId, c.QuoteId, false)):       state.All,
		string(storage.SeatsKey(c.BaseId, c.QuoteId)):             state.All,
		string(storage.BookOrderSequenceKey(c.BaseId, c.QuoteId)): state.All,
	}
}

func (*CreateOrderBook) StateKeysMaxChunks() []uint16 {
	return []uint16{storage.BalanceChunks, storage.LockedChunks, storage.BookChunks, storage.SeatsChunks}
}

func (*CreateOrderBook) OutputsWarpMessage() bool {
	return false
}

func (c *CreateOrderBook) Execute(
	ctx context.Context,
	chain chain.Rules,
	mu state.Mutable,
	val int64,
	actor codec.Address,
	txID ids.ID,
) ([][]byte, error) {

	newSeats, err := seats.InitializeTree(int32(c.SeatsSize))

	if err != nil {
		return nil, err
	}

	newBuySideBook, err := orderbook.InitializeTree(int32(c.BookSize), true)

	if err != nil {
		return nil, err
	}

	newSellSideBook, err := orderbook.InitializeTree(int32(c.BookSize), false)

	if err != nil {
		return nil, err
	}

	if err := storage.SetOrderBook(ctx, mu, c.BaseId, c.QuoteId, newBuySideBook, true); err != nil {
		return nil, err
	}

	if err := storage.SetOrderBook(ctx, mu, c.BaseId, c.QuoteId, newSellSideBook, false); err != nil {
		return nil, err
	}

	if err := storage.SetOrderBookOrderSequence(ctx, mu, c.BaseId, c.QuoteId, 1); err != nil {
		return nil, err
	}

	if err := storage.SetSeats(ctx, mu, c.BaseId, c.QuoteId, newSeats); err != nil {
		return nil, err
	}

	return nil, nil
}

func (*CreateOrderBook) ComputeUnits(chain.Rules) uint64 {
	return CreateOrderBookComputeUnits
}

func (c *CreateOrderBook) Size() int {
	return 2*ids.IDLen + consts.Uint64Len*2
}

func (c *CreateOrderBook) Marshal(p *codec.Packer) {
	p.PackID(c.BaseId)
	p.PackID(c.QuoteId)
	p.PackUint64(c.SeatsSize)
	p.PackUint64(c.BookSize)

}

func UnmarshalCreateOrderBook(p *codec.Packer) (chain.Action, error) {
	var create CreateOrderBook
	p.UnpackID(true, &create.BaseId)
	p.UnpackID(true, &create.QuoteId)
	create.SeatsSize = p.UnpackUint64(true)
	create.BookSize = p.UnpackUint64(true)

	return &create, p.Err()
}

func (*CreateOrderBook) ValidRange(chain.Rules) (int64, int64) {
	// Returning -1, -1 means that the action is always valid.
	return -1, -1
}
