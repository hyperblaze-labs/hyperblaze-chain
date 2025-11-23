// Copyright (C) 2023, Ava Labs, Inc. All rights reserved.
// See the file LICENSE for licensing terms.

package rpc

import (
	"net/http"

	"github.com/ava-labs/avalanchego/ids"

	"github.com/ava-labs/hypersdk/codec"
	"github.com/ava-labs/hypersdk/fees"
	"github.com/hyperblaze-labs/hyperblaze/consts"
	"github.com/hyperblaze-labs/hyperblaze/genesis"
)

type JSONRPCServer struct {
	c Controller
}

func NewJSONRPCServer(c Controller) *JSONRPCServer {
	return &JSONRPCServer{c}
}

type GenesisReply struct {
	Genesis *genesis.Genesis `json:"genesis"`
}

func (j *JSONRPCServer) Genesis(_ *http.Request, _ *struct{}, reply *GenesisReply) (err error) {
	reply.Genesis = j.c.Genesis()
	return nil
}

type TxArgs struct {
	TxID ids.ID `json:"txId"`
}

type TxReply struct {
	Timestamp int64           `json:"timestamp"`
	Success   bool            `json:"success"`
	Units     fees.Dimensions `json:"units"`
	Fee       uint64          `json:"fee"`
}

func (j *JSONRPCServer) Tx(req *http.Request, args *TxArgs, reply *TxReply) error {
	_, span := j.c.Tracer().Start(req.Context(), "Server.Tx")
	defer span.End()

	found, t, success, units, fee, err := j.c.GetTransaction(args.TxID)
	if err != nil {
		return err
	}
	if !found {
		return ErrTxNotFound
	}
	reply.Timestamp = t
	reply.Success = success
	reply.Units = units
	reply.Fee = fee
	return nil
}

type AssetArgs struct {
	Asset ids.ID `json:"asset"`
}

type AssetReply struct {
	Symbol   []byte `json:"symbol"`
	Decimals uint8  `json:"decimals"`
	Metadata []byte `json:"metadata"`
	Supply   uint64 `json:"supply"`
	Owner    string `json:"owner"`
}

func (j *JSONRPCServer) Asset(req *http.Request, args *AssetArgs, reply *AssetReply) error {
	ctx, span := j.c.Tracer().Start(req.Context(), "Server.Asset")
	defer span.End()

	exists, symbol, decimals, metadata, supply, owner, err := j.c.GetAssetFromState(ctx, args.Asset)
	if err != nil {
		return err
	}
	if !exists {
		return ErrAssetNotFound
	}
	reply.Symbol = symbol
	reply.Decimals = decimals
	reply.Metadata = metadata
	reply.Supply = supply
	reply.Owner = codec.MustAddressBech32(consts.HRP, owner)
	return err
}

type BalanceArgs struct {
	Address string `json:"address"`
	Asset   ids.ID `json:"asset"`
}

type OrderBookArgs struct {
	BaseId  ids.ID `json:"baseId"`
	QuoteId ids.ID `json:"quoteId"`
	Side    bool   `json:"side"`
}

type SeatsArgs struct {
	BaseId  ids.ID `json:"baseId"`
	QuoteId ids.ID `json:"quoteId"`
}

type SeatArgs struct {
	Seats    []byte `json:"seats"`
	TraderId int64  `json:"traderId"`
}

type OrderSequenceNumberArgs struct {
	BaseId  ids.ID `json:"baseId"`
	QuoteId ids.ID `json:"quoteId"`
}

type BalanceReply struct {
	Amount uint64 `json:"amount"`
}

type LockedBalanceReply struct {
	Amount uint64 `json:"amount"`
}

type OrderSequenceNumberReply struct {
	OrderSequenceNumber uint64 `json:"orderSequenceNumber"`
}

type OrderBookReply struct {
	BaseId    ids.ID `json:"baseId"`
	QuoteId   ids.ID `json:"quoteId"`
	Orderbook []byte `json:"orderbook"`
}

type SeatsReply struct {
	BaseId  ids.ID `json:"baseId"`
	QuoteId ids.ID `json:"quoteId"`
	Market  []byte `json:"market"`
}

type SeatReply struct {
	TraderId     int64 `json:"traderId"`
	BasePending  int64 `json:"basePending"`
	BaseLocked   int64 `json:"baseLocked"`
	QuotePending int64 `json:"quotePending"`
	QuoteLocked  int64 `json:"quoteLocked"`
}

func (j *JSONRPCServer) Orderbook(req *http.Request, args *OrderBookArgs, reply *OrderBookReply) error {
	ctx, span := j.c.Tracer().Start(req.Context(), "Server.Orderbook")
	defer span.End()

	base, quote, orderbook, err := j.c.GetOrderBookFromState(ctx, args.BaseId, args.QuoteId, args.Side)

	if err != nil {
		return err
	}
	reply.BaseId = base
	reply.QuoteId = quote
	reply.Orderbook = orderbook

	return err
}

func (j *JSONRPCServer) GetOrderSequenceNumber(req *http.Request, args *OrderSequenceNumberArgs, reply *OrderSequenceNumberReply) error {
	ctx, span := j.c.Tracer().Start(req.Context(), "Server.Orderbook")
	defer span.End()

	orderSequenceNumber, err := j.c.GetOrderBookOrderSequenceFromState(ctx, args.BaseId, args.QuoteId)

	if err != nil {
		return err
	}
	reply.OrderSequenceNumber = orderSequenceNumber

	return err
}

func (j *JSONRPCServer) GetSeat(req *http.Request, args *SeatArgs, reply *SeatReply) error {

	traderId, basePending, baseLocked, quotePending, quoteLocked, err := j.c.GetSeatFromMemory(args.Seats, args.TraderId)

	if err != nil {
		return err
	}
	reply.TraderId = traderId
	reply.BasePending = basePending
	reply.BaseLocked = baseLocked
	reply.QuotePending = quotePending
	reply.QuoteLocked = quoteLocked

	return err
}

func (j *JSONRPCServer) Seats(req *http.Request, args *SeatsArgs, reply *SeatsReply) error {
	ctx, span := j.c.Tracer().Start(req.Context(), "Server.Seats")
	defer span.End()

	base, quote, market, err := j.c.GetSeatsFromState(ctx, args.BaseId, args.QuoteId)

	if err != nil {
		return err
	}
	reply.BaseId = base
	reply.QuoteId = quote
	reply.Market = market

	return err
}

func (j *JSONRPCServer) Balance(req *http.Request, args *BalanceArgs, reply *BalanceReply) error {

	ctx, span := j.c.Tracer().Start(req.Context(), "Server.Balance")
	defer span.End()

	addr, err := codec.ParseAddressBech32(consts.HRP, args.Address)
	if err != nil {
		return err
	}
	balance, err := j.c.GetBalanceFromState(ctx, addr, args.Asset)
	if err != nil {
		return err
	}
	reply.Amount = balance
	return err
}

func (j *JSONRPCServer) Locked(req *http.Request, args *BalanceArgs, reply *BalanceReply) error {
	ctx, span := j.c.Tracer().Start(req.Context(), "Server.Locked")
	defer span.End()

	addr, err := codec.ParseAddressBech32(consts.HRP, args.Address)
	if err != nil {
		return err
	}
	locked, err := j.c.GetLockedFromState(ctx, addr, args.Asset)
	if err != nil {
		return err
	}
	reply.Amount = locked
	return err
}

type OrdersArgs struct {
	Pair string `json:"pair"`
}

type GetOrderArgs struct {
	OrderID ids.ID `json:"orderID"`
}

type LoanArgs struct {
	Destination ids.ID `json:"destination"`
	Asset       ids.ID `json:"asset"`
}

type LoanReply struct {
	Amount uint64 `json:"amount"`
}

func (j *JSONRPCServer) Loan(req *http.Request, args *LoanArgs, reply *LoanReply) error {
	ctx, span := j.c.Tracer().Start(req.Context(), "Server.Loan")
	defer span.End()

	amount, err := j.c.GetLoanFromState(ctx, args.Asset, args.Destination)
	if err != nil {
		return err
	}
	reply.Amount = amount
	return nil
}
