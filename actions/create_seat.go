// Copyright (C) 2023, Ava Labs, Inc. All rights reserved.
// See the file LICENSE for licensing terms.

package actions

import (
	"context"

	"github.com/ava-labs/avalanchego/ids"
	"github.com/ava-labs/hypersdk/chain"
	"github.com/ava-labs/hypersdk/codec"

	"github.com/hyperblaze-labs/hyperblaze/storage"

	"github.com/ava-labs/hypersdk/state"
)

var _ chain.Action = (*CreateSeat)(nil)

type CreateSeat struct {
	BaseId  ids.ID `json:"baseId"`
	QuoteId ids.ID `json:"quoteId"`
}

func (*CreateSeat) GetTypeID() uint8 {
	return createSeatID
}

func (c *CreateSeat) StateKeys(actor codec.Address, txID ids.ID) state.Keys {
	return state.Keys{string(storage.SeatsKey(c.BaseId, c.QuoteId)): state.All}
}

func (*CreateSeat) StateKeysMaxChunks() []uint16 {
	return []uint16{storage.SeatsChunks}
}

func (*CreateSeat) OutputsWarpMessage() bool {
	return false
}

func (c *CreateSeat) Execute(
	ctx context.Context,
	chain chain.Rules,
	mu state.Mutable,
	val int64,
	actor codec.Address,
	txID ids.ID,
) ([][]byte, error) {

	if err := storage.AddSeat(ctx, mu, c.BaseId, c.QuoteId, actor); err != nil {
		return nil, err
	}

	return nil, nil
}

func (*CreateSeat) ComputeUnits(chain.Rules) uint64 {
	return CreateSeatUnits
}

func (c *CreateSeat) Size() int {
	return 2 * ids.IDLen
}

func (c *CreateSeat) Marshal(p *codec.Packer) {
	p.PackID(c.BaseId)
	p.PackID(c.QuoteId)
}

func UnmarshalCreateSeat(p *codec.Packer) (chain.Action, error) {
	var create CreateSeat
	p.UnpackID(true, &create.BaseId)
	p.UnpackID(true, &create.QuoteId)

	return &create, p.Err()
}

func (*CreateSeat) ValidRange(chain.Rules) (int64, int64) {
	// Returning -1, -1 means that the action is always valid.
	return -1, -1
}
