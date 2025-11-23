// Copyright (C) 2023, Ava Labs, Inc. All rights reserved.
// See the file LICENSE for licensing terms.

package registry

import (
	"github.com/ava-labs/avalanchego/utils/wrappers"
	"github.com/ava-labs/hypersdk/chain"
	"github.com/ava-labs/hypersdk/codec"

	"github.com/ava-labs/hypersdk/auth"
	"github.com/hyperblaze-labs/hyperblaze/actions"
	"github.com/hyperblaze-labs/hyperblaze/consts"
)

// Setup types
func init() {
	consts.ActionRegistry = codec.NewTypeParser[chain.Action]()
	consts.AuthRegistry = codec.NewTypeParser[chain.Auth]()

	errs := &wrappers.Errs{}
	errs.Add(
		// When registering new actions, ALWAYS make sure to append at the end.
		consts.ActionRegistry.Register((&actions.Transfer{}).GetTypeID(), actions.UnmarshalTransfer),

		consts.ActionRegistry.Register((&actions.CreateAsset{}).GetTypeID(), actions.UnmarshalCreateAsset),
		consts.ActionRegistry.Register((&actions.MintAsset{}).GetTypeID(), actions.UnmarshalMintAsset),

		consts.ActionRegistry.Register((&actions.CreateLimitOrder{}).GetTypeID(), actions.UnmarshalCreateOrder),

		consts.ActionRegistry.Register((&actions.CreateSeat{}).GetTypeID(), actions.UnmarshalCreateSeat),

		consts.ActionRegistry.Register((&actions.CreateOrderBook{}).GetTypeID(), actions.UnmarshalCreateOrderBook),
		consts.ActionRegistry.Register((&actions.WithDraw{}).GetTypeID(), actions.UnmarshalWithdraw),

		// When registering new auth, ALWAYS make sure to append at the end.
		consts.AuthRegistry.Register((&auth.ED25519{}).GetTypeID(), auth.UnmarshalED25519),
		consts.AuthRegistry.Register((&auth.SECP256R1{}).GetTypeID(), auth.UnmarshalSECP256R1),
		consts.AuthRegistry.Register((&auth.BLS{}).GetTypeID(), auth.UnmarshalBLS),
	)
	if errs.Errored() {
		panic(errs.Err)
	}
}
