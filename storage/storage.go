// Copyright (C) 2023, Ava Labs, Inc. All rights reserved.
// See the file LICENSE for licensing terms.

package storage

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"sync"

	"hash/fnv"

	"capnproto.org/go/capnp/v3"
	"github.com/ava-labs/avalanchego/database"
	"github.com/ava-labs/avalanchego/ids"
	smath "github.com/ava-labs/avalanchego/utils/math"
	"github.com/ava-labs/hypersdk/codec"
	"github.com/ava-labs/hypersdk/consts"
	"github.com/ava-labs/hypersdk/fees"
	"github.com/ava-labs/hypersdk/state"
	seatshandler "github.com/hyperblaze-labs/capnproto-datastructure/capnproto/seat-tree-handler"
	seatschema "github.com/hyperblaze-labs/capnproto-datastructure/capnproto/seat-tree-schema"

	tconsts "github.com/hyperblaze-labs/hyperblaze/consts"
	structs "github.com/hyperblaze-labs/matching-engine/matching-engine/structs"
)

type ReadState func(context.Context, [][]byte) ([][]byte, []error)

// Metadata
// 0x0/ (tx)
//   -> [txID] => timestamp
//
// State
// 0x0/ (balance)
//   -> [owner|asset] => balance
// 0x1/ (assets)
//   -> [asset] => metadataLen|metadata|supply|owner|warp
// 0x2/ (orders)
//   -> [txID] => in|out|rate|remaining|owner
// 0x3/ (loans)
//   -> [assetID|destination] => amount
// 0x4/ (hypersdk-height)
// 0x5/ (hypersdk-timestamp)
// 0x6/ (hypersdk-fee)
// 0x7/ (hypersdk-incoming warp)
// 0x8/ (hypersdk-outgoing warp)

const (
	// metaDB
	txPrefix = 0x0

	// stateDB
	balancePrefix       = 0x0
	assetPrefix         = 0x1
	orderPrefix         = 0x2
	loanPrefix          = 0x3
	heightPrefix        = 0x4
	timestampPrefix     = 0x5
	feePrefix           = 0x6
	incomingWarpPrefix  = 0x7
	outgoingWarpPrefix  = 0x8
	lockedPrefix        = 0x9
	marketPrefix        = 0x10
	bookPrefix          = 0x11
	orderSequencePrefix = 0x12
)

const (
	BalanceChunks       uint16 = 1
	AssetChunks         uint16 = 7
	OrderChunks         uint16 = 5
	ExecuteChunks       uint16 = 6
	LoanChunks          uint16 = 1
	LockedChunks        uint16 = 1
	SeatsChunks         uint16 = 59999
	WithdrawChunks      uint16 = 1
	BookChunks          uint16 = 59999
	OrderSequenceChunks uint16 = 8
)

var (
	failureByte  = byte(0x0)
	successByte  = byte(0x1)
	heightKey    = []byte{heightPrefix}
	timestampKey = []byte{timestampPrefix}
	feeKey       = []byte{feePrefix}

	balanceKeyPool = sync.Pool{
		New: func() any {
			return make([]byte, 1+codec.AddressLen+ids.IDLen+consts.Uint16Len)
		},
	}

	lockedKeyPool = sync.Pool{
		New: func() any {
			return make([]byte, 1+codec.AddressLen+ids.IDLen+consts.Uint16Len)
		},
	}
)

// [txPrefix] + [txID]
func TxKey(id ids.ID) (k []byte) {
	k = make([]byte, 1+ids.IDLen)
	k[0] = txPrefix
	copy(k[1:], id[:])
	return
}

func StoreTransaction(
	_ context.Context,
	db database.KeyValueWriter,
	id ids.ID,
	t int64,
	success bool,
	units fees.Dimensions,
	fee uint64,
) error {
	k := TxKey(id)
	v := make([]byte, consts.Uint64Len+1+fees.DimensionsLen+consts.Uint64Len)
	binary.BigEndian.PutUint64(v, uint64(t))
	if success {
		v[consts.Uint64Len] = successByte
	} else {
		v[consts.Uint64Len] = failureByte
	}
	copy(v[consts.Uint64Len+1:], units.Bytes())
	binary.BigEndian.PutUint64(v[consts.Uint64Len+1+fees.DimensionsLen:], fee)
	return db.Put(k, v)
}

func GetTransaction(
	_ context.Context,
	db database.KeyValueReader,
	id ids.ID,
) (bool, int64, bool, fees.Dimensions, uint64, error) {
	k := TxKey(id)
	v, err := db.Get(k)
	if errors.Is(err, database.ErrNotFound) {
		return false, 0, false, fees.Dimensions{}, 0, nil
	}
	if err != nil {
		return false, 0, false, fees.Dimensions{}, 0, err
	}
	t := int64(binary.BigEndian.Uint64(v))
	success := true
	if v[consts.Uint64Len] == failureByte {
		success = false
	}
	d, err := fees.UnpackDimensions(v[consts.Uint64Len+1 : consts.Uint64Len+1+fees.DimensionsLen])
	if err != nil {
		return false, 0, false, fees.Dimensions{}, 0, err
	}
	fee := binary.BigEndian.Uint64(v[consts.Uint64Len+1+fees.DimensionsLen:])
	return true, t, success, d, fee, nil
}

// [accountPrefix] + [address] + [asset]
func BalanceKey(addr codec.Address, asset ids.ID) (k []byte) {
	k = balanceKeyPool.Get().([]byte)
	k[0] = balancePrefix
	copy(k[1:], addr[:])
	copy(k[1+codec.AddressLen:], asset[:])
	binary.BigEndian.PutUint16(k[1+codec.AddressLen+ids.IDLen:], BalanceChunks)
	return
}

// [accountPrefix] + [address] + [asset]
func LockedKey(addr codec.Address, asset ids.ID) (k []byte) {
	k = lockedKeyPool.Get().([]byte)
	k[0] = lockedPrefix
	copy(k[1:], addr[:])
	copy(k[1+codec.AddressLen:], asset[:])
	binary.BigEndian.PutUint16(k[1+codec.AddressLen+ids.IDLen:], BalanceChunks)
	return
}

// [base] + [quote]
func SeatsKey(baseId ids.ID, quoteId ids.ID) (k []byte) {
	k = make([]byte, 1+ids.IDLen+ids.IDLen+consts.Uint16Len)
	k[0] = marketPrefix
	copy(k[1:], baseId[:])
	copy(k[1+ids.IDLen:], quoteId[:])
	binary.BigEndian.PutUint16(k[1+ids.IDLen+ids.IDLen:], SeatsChunks)
	return
}

// If locked is 0, then account does not exist
func GetBalance(
	ctx context.Context,
	im state.Immutable,
	addr codec.Address,
	asset ids.ID,
) (uint64, error) {
	key, bal, _, err := getBalance(ctx, im, addr, asset)
	balanceKeyPool.Put(key)
	return bal, err
}

func GetOrderBookOrderSequence(
	ctx context.Context,
	im state.Immutable,
	baseId ids.ID,
	quoteId ids.ID,
) (uint64, error) {
	_, orderSequenceNumber, err := getOrderBookOrderSequence(ctx, im, baseId, quoteId)
	return orderSequenceNumber, err
}

func getBalance(
	ctx context.Context,
	im state.Immutable,
	addr codec.Address,
	asset ids.ID,
) ([]byte, uint64, bool, error) {
	k := BalanceKey(addr, asset)
	bal, exists, err := innerGetBalance(im.GetValue(ctx, k))
	return k, bal, exists, err
}

func getOrderBookOrderSequence(
	ctx context.Context,
	im state.Immutable,
	baseId ids.ID,
	quoteId ids.ID,
) ([]byte, uint64, error) {
	k := BookOrderSequenceKey(baseId, quoteId)
	orderSequenceNumber, err := innerGetOrderBookOrderSequence(im.GetValue(ctx, k))
	return k, orderSequenceNumber, err
}

func GetLocked(
	ctx context.Context,
	im state.Immutable,
	addr codec.Address,
	asset ids.ID,
) (uint64, error) {
	key, lock, _, err := getLocked(ctx, im, addr, asset)
	lockedKeyPool.Put(key)
	return lock, err
}

func getLocked(
	ctx context.Context,
	im state.Immutable,
	addr codec.Address,
	asset ids.ID,
) ([]byte, uint64, bool, error) {
	k := LockedKey(addr, asset)

	lock, exists, err := innerGetLocked(im.GetValue(ctx, k))

	return k, lock, exists, err
}

// Used to serve RPC queries
func GetBalanceFromState(
	ctx context.Context,
	f ReadState,
	addr codec.Address,
	asset ids.ID,
) (uint64, error) {
	k := BalanceKey(addr, asset)
	values, errs := f(ctx, [][]byte{k})
	bal, _, err := innerGetBalance(values[0], errs[0])
	balanceKeyPool.Put(k)
	return bal, err
}

func GetOrderSequenceFromState(
	ctx context.Context,
	f ReadState,
	baseId ids.ID,
	quoteId ids.ID,
) (uint64, error) {
	k := BookOrderSequenceKey(baseId, quoteId)
	values, errs := f(ctx, [][]byte{k})
	orderSequenceNumber, err := innerGetOrderBookOrderSequence(values[0], errs[0])
	return orderSequenceNumber, err
}

func GetOrderBookFromState(
	ctx context.Context,
	f ReadState,
	baseId ids.ID,
	quoteId ids.ID,
	side bool,
) (ids.ID, ids.ID, []byte, error) {
	k := BookKey(baseId, quoteId, side)
	values, errs := f(ctx, [][]byte{k})
	return innerGetBookRPC(values[0], baseId, quoteId, errs[0])

}

func GetSeatsFromState(
	ctx context.Context,
	f ReadState,
	baseId ids.ID,
	quoteId ids.ID,
) (ids.ID, ids.ID, []byte, error) {
	k := SeatsKey(baseId, quoteId)
	values, errs := f(ctx, [][]byte{k})
	return innerGetSeatsRPC(values[0], baseId, quoteId, errs[0])
}

func GetLockedFromState(
	ctx context.Context,
	f ReadState,
	addr codec.Address,
	asset ids.ID,
) (uint64, error) {
	k := LockedKey(addr, asset)
	values, errs := f(ctx, [][]byte{k})
	bal, _, err := innerGetLocked(values[0], errs[0])
	lockedKeyPool.Put(k)
	return bal, err
}

func innerGetLocked(
	v []byte,
	err error,
) (uint64, bool, error) {
	if errors.Is(err, database.ErrNotFound) {

		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}

	return binary.BigEndian.Uint64(v), true, nil
}

func innerGetBalance(
	v []byte,
	err error,
) (uint64, bool, error) {
	if errors.Is(err, database.ErrNotFound) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return binary.BigEndian.Uint64(v), true, nil
}

func innerGetOrderBookOrderSequence(
	v []byte,
	err error,
) (uint64, error) {
	if errors.Is(err, database.ErrNotFound) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}

	return binary.BigEndian.Uint64(v), nil
}

func SetBalance(
	ctx context.Context,
	mu state.Mutable,
	addr codec.Address,
	asset ids.ID,
	balance uint64,
) error {
	k := BalanceKey(addr, asset)
	return setBalance(ctx, mu, k, balance)
}

func SetOrderBookOrderSequence(
	ctx context.Context,
	mu state.Mutable,
	baseId ids.ID,
	quoteId ids.ID,
	newOrderSequenceNumber uint64,
) error {
	k := BookOrderSequenceKey(baseId, quoteId)
	return setOrderBookOrderSequence(ctx, mu, k, newOrderSequenceNumber)
}

func SetLocked(ctx context.Context, mu state.Mutable, addr codec.Address, asset ids.ID, locked uint64) error {
	k := LockedKey(addr, asset)
	return setLocked(ctx, mu, k, locked)
}

func setLocked(
	ctx context.Context,
	mu state.Mutable,
	key []byte,
	locked uint64,
) error {
	return mu.Insert(ctx, key, binary.BigEndian.AppendUint64(nil, locked))
}

func setOrderBook(
	ctx context.Context,
	mu state.Mutable,
	key []byte,
	orderbook []byte,
) error {
	return mu.Insert(ctx, key, orderbook)
}

func setBalance(
	ctx context.Context,
	mu state.Mutable,
	key []byte,
	balance uint64,
) error {
	return mu.Insert(ctx, key, binary.BigEndian.AppendUint64(nil, balance))
}

func setOrderBookOrderSequence(
	ctx context.Context,
	mu state.Mutable,
	key []byte,
	newSequence uint64,
) error {
	return mu.Insert(ctx, key, binary.BigEndian.AppendUint64(nil, newSequence))
}

func DeleteBalance(
	ctx context.Context,
	mu state.Mutable,
	addr codec.Address,
	asset ids.ID,
) error {
	return mu.Remove(ctx, BalanceKey(addr, asset))
}

func AddLocked(
	ctx context.Context,
	mu state.Mutable,
	addr codec.Address,
	asset ids.ID,
	amount uint64,
	create bool,
) error {

	key, bal, exists, err := getLocked(ctx, mu, addr, asset)

	if err != nil {
		return err
	}
	// Don't add locked if account doesn't exist. This
	// can be useful when processing fee refunds.
	if !exists && !create {
		fmt.Println("I don't exist")
		return nil
	}

	nbal, err := smath.Add64(bal, amount)

	if err != nil {
		return fmt.Errorf(
			"%w: could not add locked (asset=%s, bal=%d, addr=%v, amount=%d)",
			ErrInvalidBalance,
			asset,
			bal,
			codec.MustAddressBech32(tconsts.HRP, addr),
			amount,
		)
	}
	return setLocked(ctx, mu, key, nbal)
}

func AddBalance(
	ctx context.Context,
	mu state.Mutable,
	addr codec.Address,
	asset ids.ID,
	amount uint64,
	create bool,
) error {
	key, bal, exists, err := getBalance(ctx, mu, addr, asset)
	if err != nil {
		return err
	}
	// Don't add balance if account doesn't exist. This
	// can be useful when processing fee refunds.
	if !exists && !create {
		return nil
	}

	nbal, err := smath.Add64(bal, amount)
	if err != nil {
		return fmt.Errorf(
			"%w: could not add balance (asset=%s, bal=%d, addr=%v, amount=%d)",
			ErrInvalidBalance,
			asset,
			bal,
			codec.MustAddressBech32(tconsts.HRP, addr),
			amount,
		)
	}
	return setBalance(ctx, mu, key, nbal)
}

func SubBalance(
	ctx context.Context,
	mu state.Mutable,
	addr codec.Address,
	asset ids.ID,
	amount uint64,
) error {
	key, bal, _, err := getBalance(ctx, mu, addr, asset)
	if err != nil {
		return err
	}
	nbal, err := smath.Sub(bal, amount)
	if err != nil {
		return fmt.Errorf(
			"%w: could not subtract balance (asset=%s, bal=%d, addr=%v, amount=%d)",
			ErrInvalidBalance,
			asset,
			bal,
			codec.MustAddressBech32(tconsts.HRP, addr),
			amount,
		)
	}
	if nbal == 0 {
		// If there is no balance left, we should delete the record instead of
		// setting it to 0.
		return mu.Remove(ctx, key)
	}
	return setBalance(ctx, mu, key, nbal)
}

func SubLocked(
	ctx context.Context,
	mu state.Mutable,
	addr codec.Address,
	asset ids.ID,
	amount uint64,
) error {
	key, bal, _, err := getLocked(ctx, mu, addr, asset)

	if err != nil {
		return err
	}

	nbal, err := smath.Sub(bal, amount)
	if err != nil {
		return fmt.Errorf(
			"%w: could not subtract locked balance (asset=%s, lock=%d, addr=%v, amount=%d)",
			ErrInvalidBalance,
			asset,
			bal,
			codec.MustAddressBech32(tconsts.HRP, addr),
			amount,
		)
	}
	if nbal == 0 {
		// If there is no balance left, we should delete the record instead of
		// setting it to 0.
		return mu.Remove(ctx, key)
	}
	return setLocked(ctx, mu, key, nbal)
}

// [assetPrefix] + [address]
func AssetKey(asset ids.ID) (k []byte) {
	k = make([]byte, 1+ids.IDLen+consts.Uint16Len)
	k[0] = assetPrefix
	copy(k[1:], asset[:])
	binary.BigEndian.PutUint16(k[1+ids.IDLen:], AssetChunks)
	return
}

// Used to serve RPC queries
func GetAssetFromState(
	ctx context.Context,
	f ReadState,
	asset ids.ID,
) (bool, []byte, uint8, []byte, uint64, codec.Address, error) {
	values, errs := f(ctx, [][]byte{AssetKey(asset)})
	return innerGetAsset(values[0], errs[0])
}

func GetAsset(
	ctx context.Context,
	im state.Immutable,
	asset ids.ID,
) (bool, []byte, uint8, []byte, uint64, codec.Address, error) {
	k := AssetKey(asset)
	return innerGetAsset(im.GetValue(ctx, k))
}

func innerGetSeats(v []byte, err error) ([]byte, error) {
	if errors.Is(err, database.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return v, nil
}

func GetSeats(
	ctx context.Context,
	im state.Mutable,
	baseId ids.ID,
	quoteId ids.ID,
) ([]byte, error) {
	k := SeatsKey(baseId, quoteId)

	v, err := innerGetSeats(im.GetValue(ctx, k))

	if err != nil {
		return nil, err
	}

	return v, nil
}

func AddSeat(
	ctx context.Context,
	mu state.Mutable,
	baseId ids.ID,
	quoteId ids.ID,
	actor codec.Address,
) error {

	k := SeatsKey(baseId, quoteId)
	market, err := GetSeats(ctx, mu, baseId, quoteId)

	newBuf := make([]byte, len(market))
	copy(newBuf, market)

	if err != nil {
		fmt.Println("CHECKER 1")
		return err
	}

	msg, err := capnp.Unmarshal(newBuf)
	if err != nil {
		fmt.Println("CHECKER 2")
		return err
	}

	msg.ResetReadLimit(64 << 40)

	rootTree, err := seatschema.ReadRootTree(msg)
	if err != nil {
		fmt.Println("CHECKER 3")
		return err
	}

	h := fnv.New64a()
	h.Write(actor[:])

	err = seatshandler.SeatsInsertSeat(rootTree, int64(h.Sum64()&0x7FFFFFFFFFFFFFFF))

	if err != nil {
		fmt.Println("CHECKER 4")
		return err
	}

	err = mu.Insert(ctx, k, newBuf)

	if err != nil {
		fmt.Println("CHECKER 5")
		return err
	}

	return nil
}

func SettleSeats(
	ctx context.Context,
	mu state.Mutable,
	baseId ids.ID,
	quoteId ids.ID,
	actor int64,
	receiver int64,
	trade structs.Trade,
	side bool,
) error {

	k := SeatsKey(baseId, quoteId)
	seats, err := GetSeats(ctx, mu, baseId, quoteId)

	newBuf := make([]byte, len(seats))
	copy(newBuf, seats)

	if err != nil {
		return err
	}

	msg, err := capnp.Unmarshal(newBuf)
	if err != nil {
		return err
	}

	rootSeats, err := seatschema.ReadRootTree(msg)
	if err != nil {
		return err
	}

	receiverSeat, err := seatshandler.SeatsGetSeat(rootSeats, receiver)
	if err != nil {
		return err
	}

	receiverSeatValue, err := receiverSeat.Value()
	if err != nil {
		return err
	}

	actorSeat, err := seatshandler.SeatsGetSeat(rootSeats, actor)
	if err != nil {
		return err
	}

	actorSeatValue, err := actorSeat.Value()
	if err != nil {
		return err
	}

	if side {

		quoteQuantity := trade.ExchangedQuantity * trade.MatchedPrice / 1_000_000
		receiverSeatValue.SetQuotePending(receiverSeatValue.QuotePending() + quoteQuantity)
		receiverSeatValue.SetBaseLocked(receiverSeatValue.BaseLocked() - trade.ExchangedQuantity)

		actorSeatValue.SetBasePending(actorSeatValue.BasePending() + trade.ExchangedQuantity)
		actorSeatValue.SetQuoteLocked(actorSeatValue.QuoteLocked() - quoteQuantity)

	} else {

		quoteQuantity := trade.ExchangedQuantity * trade.MatchedPrice / 1_000_000

		receiverSeatValue.SetQuoteLocked(receiverSeatValue.QuoteLocked() - quoteQuantity)
		receiverSeatValue.SetBasePending(receiverSeatValue.BasePending() + trade.ExchangedQuantity)

		actorSeatValue.SetQuotePending(actorSeatValue.QuotePending() + quoteQuantity)
		actorSeatValue.SetBaseLocked(actorSeatValue.BaseLocked() - trade.ExchangedQuantity)
	}

	err = mu.Insert(ctx, k, newBuf)
	if err != nil {
		return err
	}

	return nil
}

func ResetSeatQuoteBalance(
	ctx context.Context,
	mu state.Mutable,
	base string,
	quote string,
	actor codec.Address,
) error {

	/*k := MarketKey(base, quote)
	market, err := GetMarket(ctx, mu, base, quote)

	newBuf := make([]byte, len(market))
	copy(newBuf, market)

	if err != nil {
		return err
	}

	seat := capnproto.GetSeatCapn(newBuf, actor)

	seat.SetQuoteBalance(0)

	err = mu.Insert(ctx, k, newBuf)

	if err != nil {
		return err
	}
	*/

	return nil

}

func AddSeatQuoteBalance(
	ctx context.Context,
	mu state.Mutable,
	baseId ids.ID,
	quoteId ids.ID,
	balance uint64,
	actor codec.Address,
) error {
	k := SeatsKey(baseId, quoteId)
	seats, err := GetSeats(ctx, mu, baseId, quoteId)
	if err != nil {
		return err
	}

	newBuf := make([]byte, len(seats))
	copy(newBuf, seats)

	msg, err := capnp.Unmarshal(newBuf)
	if err != nil {
		return err
	}

	rootSeats, err := seatschema.ReadRootTree(msg)
	if err != nil {
		return err
	}

	h := fnv.New64a()
	_, err = h.Write(actor[:])
	if err != nil {
		return err
	}

	seat, err := seatshandler.SeatsGetSeat(rootSeats, int64(h.Sum64()&0x7FFFFFFFFFFFFFFF))
	if err != nil {
		return err
	}

	seatValue, err := seat.Value()
	if err != nil {
		return err
	}

	seatValue.SetQuoteLocked(seatValue.QuoteLocked() + int64(balance)&0x7FFFFFFFFFFFFFFF)

	err = mu.Insert(ctx, k, newBuf)
	if err != nil {
		return err
	}

	return err

}

func AddSeatBaseBalance(
	ctx context.Context,
	mu state.Mutable,
	baseId ids.ID,
	quoteId ids.ID,
	balance uint64,
	actor codec.Address,
) error {
	k := SeatsKey(baseId, quoteId)
	seats, err := GetSeats(ctx, mu, baseId, quoteId)
	if err != nil {
		return err
	}

	newBuf := make([]byte, len(seats))
	copy(newBuf, seats)

	msg, err := capnp.Unmarshal(newBuf)
	if err != nil {
		return err
	}

	rootSeats, err := seatschema.ReadRootTree(msg)
	if err != nil {
		return err
	}

	h := fnv.New64a()
	_, err = h.Write(actor[:])
	if err != nil {
		return err
	}

	seat, err := seatshandler.SeatsGetSeat(rootSeats, int64(h.Sum64()&0x7FFFFFFFFFFFFFFF))
	if err != nil {
		return err
	}

	seatValue, err := seat.Value()
	if err != nil {
		return err
	}

	seatValue.SetBaseLocked(seatValue.BaseLocked() + int64(balance)&0x7FFFFFFFFFFFFFFF)

	err = mu.Insert(ctx, k, newBuf)
	if err != nil {
		return err
	}

	return err

}

func innerGetAsset(
	v []byte,
	err error,
) (bool, []byte, uint8, []byte, uint64, codec.Address, error) {
	if errors.Is(err, database.ErrNotFound) {
		return false, nil, 0, nil, 0, codec.EmptyAddress, nil
	}
	if err != nil {
		return false, nil, 0, nil, 0, codec.EmptyAddress, err
	}
	symbolLen := binary.BigEndian.Uint16(v)
	symbol := v[consts.Uint16Len : consts.Uint16Len+symbolLen]
	decimals := v[consts.Uint16Len+symbolLen]
	metadataLen := binary.BigEndian.Uint16(v[consts.Uint16Len+symbolLen+consts.Uint8Len:])
	metadata := v[consts.Uint16Len+symbolLen+consts.Uint8Len+consts.Uint16Len : consts.Uint16Len+symbolLen+consts.Uint8Len+consts.Uint16Len+metadataLen]
	supply := binary.BigEndian.Uint64(v[consts.Uint16Len+symbolLen+consts.Uint8Len+consts.Uint16Len+metadataLen:])
	var addr codec.Address
	copy(addr[:], v[consts.Uint16Len+symbolLen+consts.Uint8Len+consts.Uint16Len+metadataLen+consts.Uint64Len:])
	return true, symbol, decimals, metadata, supply, addr, nil
}

func SetAsset(
	ctx context.Context,
	mu state.Mutable,
	asset ids.ID,
	symbol []byte,
	decimals uint8,
	metadata []byte,
	supply uint64,
	owner codec.Address,
) error {
	k := AssetKey(asset)
	symbolLen := len(symbol)
	metadataLen := len(metadata)
	v := make([]byte, consts.Uint16Len+symbolLen+consts.Uint8Len+consts.Uint16Len+metadataLen+consts.Uint64Len+codec.AddressLen)
	binary.BigEndian.PutUint16(v, uint16(symbolLen))
	copy(v[consts.Uint16Len:], symbol)
	v[consts.Uint16Len+symbolLen] = decimals
	binary.BigEndian.PutUint16(v[consts.Uint16Len+symbolLen+consts.Uint8Len:], uint16(metadataLen))
	copy(v[consts.Uint16Len+symbolLen+consts.Uint8Len+consts.Uint16Len:], metadata)
	binary.BigEndian.PutUint64(v[consts.Uint16Len+symbolLen+consts.Uint8Len+consts.Uint16Len+metadataLen:], supply)
	copy(v[consts.Uint16Len+symbolLen+consts.Uint8Len+consts.Uint16Len+metadataLen+consts.Uint64Len:], owner[:])
	return mu.Insert(ctx, k, v)
}

func SetSeats(
	ctx context.Context,
	mu state.Mutable,
	baseId ids.ID,
	quoteId ids.ID,
	seats []byte,
) error {
	k := SeatsKey(baseId, quoteId)
	err := mu.Insert(ctx, k, seats)
	if err != nil {
		return err
	}

	return nil
}

func RemoveOrderBook(
	ctx context.Context,
	mu state.Mutable,
	baseId ids.ID,
	quoteId ids.ID,
	direction bool,
) error {
	k := BookKey(baseId, quoteId, direction)

	return mu.Remove(ctx, k)
}

func SetOrderBook(
	ctx context.Context,
	mu state.Mutable,
	baseId ids.ID,
	quoteId ids.ID,
	orderbook []byte,
	direction bool,
) error {

	k := BookKey(baseId, quoteId, direction)

	return setOrderBook(ctx, mu, k, orderbook)
}

func DeleteAsset(ctx context.Context, mu state.Mutable, asset ids.ID) error {
	k := AssetKey(asset)
	return mu.Remove(ctx, k)
}

// [bookPrefix] + [base] + [quote] + [direction]
func BookKey(baseId ids.ID, quoteId ids.ID, direction bool) (k []byte) {

	k = make([]byte, 1+ids.IDLen+ids.IDLen+consts.BoolLen+consts.Uint16Len)
	k[0] = bookPrefix
	pos := 1
	copy(k[pos:], baseId[:])
	pos += ids.IDLen
	copy(k[pos:], quoteId[:])
	pos += ids.IDLen

	binary.BigEndian.PutUint16(k[pos:], BookChunks)

	if direction {
		k[pos] = 1
	} else {
		k[pos] = 0
	}
	return
}

// [orderSequencePrefix] + [base] + [quote]
func BookOrderSequenceKey(baseId ids.ID, quoteId ids.ID) (k []byte) {

	k = make([]byte, 1+ids.IDLen+ids.IDLen+consts.BoolLen+consts.Uint16Len)
	k[0] = orderSequencePrefix
	pos := 1
	copy(k[pos:], baseId[:])
	pos += ids.IDLen
	copy(k[pos:], quoteId[:])
	pos += ids.IDLen

	binary.BigEndian.PutUint16(k[pos:], OrderSequenceChunks)

	return
}

// [orderPrefix] + [txID]
func OrderKey(txID ids.ID) (k []byte) {
	k = make([]byte, 1+ids.IDLen+consts.Uint16Len)
	k[0] = orderPrefix
	copy(k[1:], txID[:])
	binary.BigEndian.PutUint16(k[1+ids.IDLen:], OrderChunks)
	return
}

func innerGetBook(v []byte, baseId ids.ID, quoteId ids.ID, err error) (ids.ID, ids.ID, []byte, error) {
	if errors.Is(err, database.ErrNotFound) {
		return ids.Empty, ids.Empty, nil, err
	}
	if err != nil {
		return ids.Empty, ids.Empty, nil, err
	}

	if err != nil {
		return ids.Empty, ids.Empty, nil, err
	}

	return baseId, quoteId, v, nil
}

func innerGetSeatsRPC(v []byte, baseId ids.ID, quoteId ids.ID, err error) (ids.ID, ids.ID, []byte, error) {
	if errors.Is(err, database.ErrNotFound) {
		return ids.Empty, ids.Empty, nil, err
	}
	if err != nil {
		return ids.Empty, ids.Empty, nil, err
	}

	return baseId, quoteId, v, nil
}

func innerGetBookRPC(v []byte, baseId ids.ID, quoteId ids.ID, err error) (ids.ID, ids.ID, []byte, error) {

	if errors.Is(err, database.ErrNotFound) {
		return ids.Empty, ids.Empty, nil, err
	}
	if err != nil {
		return ids.Empty, ids.Empty, nil, err
	}

	return baseId, quoteId, v, nil
}

func GetOrderBook(
	ctx context.Context,
	im state.Immutable,
	baseId ids.ID,
	quoteId ids.ID,
	direction bool,
) (ids.ID, ids.ID, []byte, error) {
	k := BookKey(baseId, quoteId, direction)
	v, err := im.GetValue(ctx, k)

	if err != nil {
		return ids.Empty, ids.Empty, nil, fmt.Errorf("error retrieving value: %w", err)
	}

	//newBuyBookBuf := make([]byte, len(v))
	//copy(newBuyBookBuf, v)

	return innerGetBook(v, baseId, quoteId, err)
}

func GetOrder(
	ctx context.Context,
	im state.Immutable,
	order ids.ID,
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
	k := OrderKey(order)
	v, err := im.GetValue(ctx, k)
	return innerGetOrder(v, err)
}

// Used to serve RPC queries
func GetOrderFromState(
	ctx context.Context,
	f ReadState,
	order ids.ID,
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
	values, errs := f(ctx, [][]byte{OrderKey(order)})
	return innerGetOrder(values[0], errs[0])
}

func InnerGetOrder(v []byte, err error) (
	bool, // exists
	ids.ID, // in
	uint64, // inTick
	ids.ID, // out
	uint64, // outTick
	uint64, // remaining
	codec.Address, // owner
	bool, // side
	error,
) {
	if errors.Is(err, database.ErrNotFound) {
		return false, ids.Empty, 0, ids.Empty, 0, 0, codec.EmptyAddress, false, nil
	}
	if err != nil {
		return false, ids.Empty, 0, ids.Empty, 0, 0, codec.EmptyAddress, false, err
	}
	expectedLength := ids.IDLen*2 + consts.Uint64Len*3 + codec.AddressLen + 1
	if len(v) < expectedLength {
		return false, ids.Empty, 0, ids.Empty, 0, 0, codec.EmptyAddress, false, errors.New("invalid data length")
	}
	var in ids.ID
	copy(in[:], v[:ids.IDLen])
	inTick := binary.BigEndian.Uint64(v[ids.IDLen:])
	var out ids.ID
	copy(out[:], v[ids.IDLen+consts.Uint64Len:ids.IDLen*2+consts.Uint64Len])
	outTick := binary.BigEndian.Uint64(v[ids.IDLen*2+consts.Uint64Len:])
	supply := binary.BigEndian.Uint64(v[ids.IDLen*2+consts.Uint64Len*2:])
	var owner codec.Address
	copy(owner[:], v[ids.IDLen*2+consts.Uint64Len*3:])
	side := v[ids.IDLen*2+consts.Uint64Len*3+codec.AddressLen] != 0

	return true, in, inTick, out, outTick, supply, owner, side, nil
}

func innerGetOrder(v []byte, err error) (
	bool, // exists
	ids.ID, // in
	uint64, // inTick
	ids.ID, // out
	uint64, // outTick
	uint64, // remaining
	codec.Address, // owner
	bool, //filled
	codec.Address, // matched
	error,
) {
	if errors.Is(err, database.ErrNotFound) {
		return false, ids.Empty, 0, ids.Empty, 0, 0, codec.EmptyAddress, false, codec.EmptyAddress, nil
	}
	if err != nil {
		return false, ids.Empty, 0, ids.Empty, 0, 0, codec.EmptyAddress, false, codec.EmptyAddress, nil
	}
	var in ids.ID
	copy(in[:], v[:ids.IDLen])
	inTick := binary.BigEndian.Uint64(v[ids.IDLen:])
	var out ids.ID
	copy(out[:], v[ids.IDLen+consts.Uint64Len:ids.IDLen*2+consts.Uint64Len])
	outTick := binary.BigEndian.Uint64(v[ids.IDLen*2+consts.Uint64Len:])
	supply := binary.BigEndian.Uint64(v[ids.IDLen*2+consts.Uint64Len*2:])
	var owner codec.Address
	copy(owner[:], v[ids.IDLen*2+consts.Uint64Len*3:])
	var filled bool
	filled = v[ids.IDLen*3+consts.Uint64Len*3+1+codec.AddressLen] != 0
	var matched codec.Address
	copy(matched[:], v[ids.IDLen*3+consts.Uint64Len*3+1+codec.AddressLen+1:])
	return true, in, inTick, out, outTick, supply, owner, filled, matched, nil
}

func DeleteOrder(ctx context.Context, mu state.Mutable, order ids.ID) error {
	k := OrderKey(order)
	return mu.Remove(ctx, k)
}

// [loanPrefix] + [asset] + [destination]
func LoanKey(asset ids.ID, destination ids.ID) (k []byte) {
	k = make([]byte, 1+ids.IDLen*2+consts.Uint16Len)
	k[0] = loanPrefix
	copy(k[1:], asset[:])
	copy(k[1+ids.IDLen:], destination[:])
	binary.BigEndian.PutUint16(k[1+ids.IDLen*2:], LoanChunks)
	return
}

// Used to serve RPC queries
func GetLoanFromState(
	ctx context.Context,
	f ReadState,
	asset ids.ID,
	destination ids.ID,
) (uint64, error) {
	values, errs := f(ctx, [][]byte{LoanKey(asset, destination)})
	return innerGetLoan(values[0], errs[0])
}

func innerGetLoan(v []byte, err error) (uint64, error) {
	if errors.Is(err, database.ErrNotFound) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint64(v), nil
}

func GetLoan(
	ctx context.Context,
	im state.Immutable,
	asset ids.ID,
	destination ids.ID,
) (uint64, error) {
	k := LoanKey(asset, destination)
	v, err := im.GetValue(ctx, k)
	return innerGetLoan(v, err)
}

func SetLoan(
	ctx context.Context,
	mu state.Mutable,
	asset ids.ID,
	destination ids.ID,
	amount uint64,
) error {
	k := LoanKey(asset, destination)
	return mu.Insert(ctx, k, binary.BigEndian.AppendUint64(nil, amount))
}

func AddLoan(
	ctx context.Context,
	mu state.Mutable,
	asset ids.ID,
	destination ids.ID,
	amount uint64,
) error {
	loan, err := GetLoan(ctx, mu, asset, destination)
	if err != nil {
		return err
	}
	nloan, err := smath.Add64(loan, amount)
	if err != nil {
		return fmt.Errorf(
			"%w: could not add loan (asset=%s, destination=%s, amount=%d)",
			ErrInvalidBalance,
			asset,
			destination,
			amount,
		)
	}
	return SetLoan(ctx, mu, asset, destination, nloan)
}

func SubLoan(
	ctx context.Context,
	mu state.Mutable,
	asset ids.ID,
	destination ids.ID,
	amount uint64,
) error {
	loan, err := GetLoan(ctx, mu, asset, destination)
	if err != nil {
		return err
	}
	nloan, err := smath.Sub(loan, amount)
	if err != nil {
		return fmt.Errorf(
			"%w: could not subtract loan (asset=%s, destination=%s, amount=%d)",
			ErrInvalidBalance,
			asset,
			destination,
			amount,
		)
	}
	if nloan == 0 {
		// If there is no balance left, we should delete the record instead of
		// setting it to 0.
		return mu.Remove(ctx, LoanKey(asset, destination))
	}
	return SetLoan(ctx, mu, asset, destination, nloan)
}

func HeightKey() (k []byte) {
	return heightKey
}

func TimestampKey() (k []byte) {
	return timestampKey
}

func FeeKey() (k []byte) {
	return feeKey
}

func IncomingWarpKeyPrefix(sourceChainID ids.ID, msgID ids.ID) (k []byte) {
	k = make([]byte, 1+ids.IDLen*2)
	k[0] = incomingWarpPrefix
	copy(k[1:], sourceChainID[:])
	copy(k[1+ids.IDLen:], msgID[:])
	return k
}

func OutgoingWarpKeyPrefix(txID ids.ID) (k []byte) {
	k = make([]byte, 1+ids.IDLen)
	k[0] = outgoingWarpPrefix
	copy(k[1:], txID[:])
	return k
}
