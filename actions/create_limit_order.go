// Copyright (C) 2023, Ava Labs, Inc. All rights reserved.
// See the file LICENSE for licensing terms.

package actions

import (
	"context"
	"fmt"
	"hash/fnv"

	"capnproto.org/go/capnp/v3"
	"github.com/ava-labs/avalanchego/ids"
	"github.com/ava-labs/hypersdk/chain"
	"github.com/ava-labs/hypersdk/codec"
	"github.com/ava-labs/hypersdk/consts"
	orderbookschema "github.com/hyperblaze-labs/capnproto-datastructure/capnproto/orderbook-tree-schema"
	engine "github.com/hyperblaze-labs/matching-engine/matching-engine/matching-engine-handler"
	structs "github.com/hyperblaze-labs/matching-engine/matching-engine/structs"

	"github.com/hyperblaze-labs/hyperblaze/storage"

	"github.com/ava-labs/hypersdk/state"
)

var _ chain.Action = (*CreateLimitOrder)(nil)

type CreateLimitOrder struct {
	BaseId     ids.ID `json:"baseId"`
	QuoteId    ids.ID `json:"quoteId"`
	BaseAmount uint64 `json:"baseAmount"`
	Price      uint64 `json:"price"`
	Side       bool   `json:"side"`
}

func (*CreateLimitOrder) GetTypeID() uint8 {
	return createOrderID
}

func (c *CreateLimitOrder) StateKeys(actor codec.Address, txID ids.ID) state.Keys {
	return state.Keys{
		string(storage.BalanceKey(actor, c.QuoteId)):              state.Read | state.Write,
		string(storage.BalanceKey(actor, c.BaseId)):               state.Read | state.Write,
		string(storage.SeatsKey(c.BaseId, c.QuoteId)):             state.All,
		string(storage.BookKey(c.BaseId, c.QuoteId, true)):        state.All,
		string(storage.BookKey(c.BaseId, c.QuoteId, false)):       state.All,
		string(storage.OrderKey(txID)):                            state.All,
		string(storage.BookOrderSequenceKey(c.BaseId, c.QuoteId)): state.All,
	}
}

func (*CreateLimitOrder) StateKeysMaxChunks() []uint16 {
	return []uint16{storage.BalanceChunks, storage.LockedChunks, storage.BookChunks, storage.SeatsChunks}
}

func (*CreateLimitOrder) OutputsWarpMessage() bool {
	return false
}

func (c *CreateLimitOrder) Execute(
	ctx context.Context,
	chain chain.Rules,
	mu state.Mutable,
	val int64,
	actor codec.Address,
	txID ids.ID,
) ([][]byte, error) {

	if c.BaseId == c.QuoteId {
		return nil, ErrOutputSameInOut
	}
	if c.BaseAmount == 0 {
		return nil, ErrOutputInTickZero
	}

	if c.Price == 0 {
		return nil, ErrOutputPriceZero
	}

	// Processing amount of tokens the seller or the buyer will have to lock in his seat
	if c.Side {

		// Calculating the amount of quote tokens the bidder will have to lock. Diving the multiplication by the token decimal
		// 1_000_000 should be a variable and not hardcoded
		quoteAmount := c.BaseAmount * c.Price / 1_000_000

		// Substracting the amount of quote token from the user balance
		if err := storage.SubBalance(ctx, mu, actor, c.QuoteId, quoteAmount); err != nil {
			fmt.Println(err, c.BaseAmount, c.Price)
			return nil, err
		}

		// Locking the amount of quote token of the user in his seat
		if err := storage.AddSeatQuoteBalance(ctx, mu, c.BaseId, c.QuoteId, quoteAmount, actor); err != nil {
			fmt.Println(err, c.BaseAmount, c.Price)

			return nil, err
		}

	} else {

		// Substracting the amount of base token the asker wants to sell
		if err := storage.SubBalance(ctx, mu, actor, c.BaseId, c.BaseAmount); err != nil {
			return nil, err
		}

		// Locking the amount of base token of the user in his seat
		if err := storage.AddSeatBaseBalance(ctx, mu, c.BaseId, c.QuoteId, c.BaseAmount, actor); err != nil {
			return nil, err
		}

	}

	// Getting order sequence number of the market
	orderSequenceNumber, err := storage.GetOrderBookOrderSequence(ctx, mu, c.BaseId, c.QuoteId)

	// Getting encoded buy orderbook from storage
	_, _, encodedBuySideBook, err := storage.GetOrderBook(ctx, mu, c.BaseId, c.QuoteId, true)

	if err != nil {
		return nil, ErrBookLoadFailed
	}

	// Making of copy of it in a new array
	newBuyBookBuf := make([]byte, len(encodedBuySideBook))
	copy(newBuyBookBuf, encodedBuySideBook)

	// Getting the capnproto msg from the new buffer
	msg1, err := capnp.Unmarshal(newBuyBookBuf)
	if err != nil {
		return nil, err
	}

	msg1.ResetReadLimit(64 << 40)

	// Getting the root of the tree from the previous msg
	rootBuySideBook, err := orderbookschema.ReadRootTree(msg1)
	if err != nil {
		return nil, err
	}

	// Getting encoded sell orderbook from storage
	_, _, encodedSellSideBook, err := storage.GetOrderBook(ctx, mu, c.BaseId, c.QuoteId, false)

	if err != nil {
		return nil, ErrBookLoadFailed
	}

	// Making of copy of it in a new array
	newSellBookBuf := make([]byte, len(encodedSellSideBook))
	copy(newSellBookBuf, encodedSellSideBook)

	// Getting the capnproto msg from the new buffer
	msg2, err := capnp.Unmarshal(newSellBookBuf)
	if err != nil {
		return nil, err
	}

	msg2.ResetReadLimit(64 << 40)

	// Getting the root of the tree from the previous msg
	rootSellSideBook, err := orderbookschema.ReadRootTree(msg2)
	if err != nil {
		return nil, err
	}

	// Hashing actor public key into an Uint64 (Need to find a hashing algorithm that returns int64 instead of uint64)
	hashedActor := fnv.New64a()
	_, err = hashedActor.Write(actor[:])
	if err != nil {
		return nil, err
	}

	// Creating new order and converting every variables to int64
	newOrder := structs.Order{
		Price:    int64(c.Price) & 0x7FFFFFFFFFFFFFFF,
		Quantity: int64(c.BaseAmount) & 0x7FFFFFFFFFFFFFFF,
		TraderId: int64(hashedActor.Sum64()) & 0x7FFFFFFFFFFFFFFF,
		Side:     c.Side,
	}

	// Calling the matching engine by passing the newOrder, the buy orderbook and the sell orderbook
	trades, err := engine.MatchingEngine(&newOrder, rootBuySideBook, rootSellSideBook, int64(orderSequenceNumber)&0x7FFFFFFFFFFFFFFF)
	if err != nil {
		return nil, err
	}

	price := int64(0)
	volume := int64(0)

	// Going trough the list of trades that happened during the matching
	for _, trade := range trades {

		// Doing accounting between the matched users seats
		if err := storage.SettleSeats(ctx, mu, c.BaseId, c.QuoteId, int64(hashedActor.Sum64())&0x7FFFFFFFFFFFFFFF, trade.Receiver, trade, c.Side); err != nil {
			return nil, err
		}

		volume += trade.ExchangedQuantity
		price += (trade.ExchangedQuantity * trade.MatchedPrice)
	}

	if volume > 0 {
		price /= volume
	}

	// Storing back the modified state of the buy orderbook
	if err := storage.SetOrderBook(ctx, mu, c.BaseId, c.QuoteId, newBuyBookBuf, true); err != nil {

		return nil, ErrBookLoadFailed
	}

	// Storing back the modified state of the sell orderbook
	if err := storage.SetOrderBook(ctx, mu, c.BaseId, c.QuoteId, newSellBookBuf, false); err != nil {

		return nil, ErrBookLoadFailed
	}

	// Incrementing the order sequence number by 1 and storing it back to storage
	orderSequenceNumber += 1

	if err := storage.SetOrderBookOrderSequence(ctx, mu, c.BaseId, c.QuoteId, orderSequenceNumber); err != nil {
		return nil, ErrOrderSequenceFailed
	}

	or := &OrderResult{Price: price, Amount: volume, Side: c.Side}
	output, err := or.Marshal()
	if err != nil {
		return nil, err
	}
	return [][]byte{output}, nil
}

func (*CreateLimitOrder) ComputeUnits(chain.Rules) uint64 {
	return CreateOrderComputeUnits
}

func (c *CreateLimitOrder) Size() int {
	return codec.AddressLen + ids.IDLen*2 + consts.Uint64Len*2 + consts.BoolLen
}

func (c *CreateLimitOrder) Marshal(p *codec.Packer) {
	p.PackID(c.BaseId)
	p.PackID(c.QuoteId)
	p.PackUint64(c.BaseAmount)
	p.PackUint64(c.Price)
	p.PackBool(c.Side)

}

func UnmarshalCreateOrder(p *codec.Packer) (chain.Action, error) {
	var create CreateLimitOrder
	p.UnpackID(false, &create.BaseId)
	p.UnpackID(false, &create.QuoteId)
	create.BaseAmount = p.UnpackUint64(true)
	create.Price = p.UnpackUint64(true)
	create.Side = p.UnpackBool()

	return &create, p.Err()
}

func (*CreateLimitOrder) ValidRange(chain.Rules) (int64, int64) {
	// Returning -1, -1 means that the action is always valid.
	return -1, -1
}

func PairID(in ids.ID, out ids.ID) string {
	return fmt.Sprintf("%s-%s", in.String(), out.String())
}

// OrderResult is a custom successful response output that provides information
// about a successful trade.
type OrderResult struct {
	Price  int64 `json:"price"`
	Amount int64 `json:"amount"`
	Side   bool  `json:"side"`
}

func UnmarshalOrderResult(b []byte) (*OrderResult, error) {
	p := codec.NewReader(b, consts.Uint64Len*3)
	var result OrderResult
	result.Price = p.UnpackInt64(true)
	result.Amount = p.UnpackInt64(true)
	result.Side = p.UnpackBool()
	return &result, p.Err()
}

func (o *OrderResult) Marshal() ([]byte, error) {
	p := codec.NewWriter(consts.Uint64Len*3, consts.Uint64Len*3)
	p.PackInt64(o.Price)
	p.PackInt64(o.Amount)
	p.PackBool(o.Side)
	return p.Bytes(), p.Err()
}
