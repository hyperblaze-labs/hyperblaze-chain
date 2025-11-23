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

var _ chain.Action = (*WithDraw)(nil)

type WithDraw struct {
	BaseId  ids.ID `json:"baseId"`
	QuoteId ids.ID `json:"quoteId"`
}

func (*WithDraw) GetTypeID() uint8 {
	return withdrawID
}

func (c *WithDraw) StateKeys(actor codec.Address, txID ids.ID) state.Keys {
	return state.Keys{
		string(storage.BalanceKey(actor, c.BaseId)):  state.Read | state.Write,
		string(storage.BalanceKey(actor, c.QuoteId)): state.Read | state.Write,

		string(storage.SeatsKey(c.BaseId, c.QuoteId)): state.All,
	}
}

func (*WithDraw) StateKeysMaxChunks() []uint16 {
	return []uint16{storage.WithdrawChunks}
}

func (*WithDraw) OutputsWarpMessage() bool {
	return false
}

func (c *WithDraw) Execute(
	ctx context.Context,
	chain chain.Rules,
	mu state.Mutable,
	val int64,
	actor codec.Address,
	txID ids.ID,
) ([][]byte, error) {

	/*market, err := storage.GetMarket(ctx, mu, c.Base, c.Quote)

	if err != nil {
		return nil, ErrMarketLoadFailed
	}

	actorSeat := capnproto.GetSeatCapn(market, actor)

	if err := storage.AddBalance(ctx, mu, actor, c.AssetId, actorSeat.QuoteBalance(), true); err != nil {

		return nil, err
	}

	if err := storage.ResetSeatQuoteBalance(ctx, mu, c.Base, c.Quote, actor); err != nil {

		return nil, err
	}

	*/
	return nil, nil
}

func (*WithDraw) ComputeUnits(chain.Rules) uint64 {
	return WithDrawComputeUnits
}

func (c *WithDraw) Size() int {
	return ids.IDLen * 2
}

func (c *WithDraw) Marshal(p *codec.Packer) {
	p.PackID(c.BaseId)
	p.PackID(c.QuoteId)
}

func UnmarshalWithdraw(p *codec.Packer) (chain.Action, error) {
	var create WithDraw
	p.UnpackID(true, &create.BaseId)
	p.UnpackID(true, &create.QuoteId)
	return &create, p.Err()
}

func (*WithDraw) ValidRange(chain.Rules) (int64, int64) {
	// Returning -1, -1 means that the action is always valid.
	return -1, -1
}
