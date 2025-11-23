// Copyright (C) 2023, Ava Labs, Inc. All rights reserved.
// See the file LICENSE for licensing terms.

//nolint:lll
package cmd

import (
	"context"
	"math"
	"math/rand/v2"
	"time"

	"github.com/ava-labs/avalanchego/ids"
	"github.com/ava-labs/hypersdk/chain"
	"github.com/ava-labs/hypersdk/codec"
	"github.com/ava-labs/hypersdk/consts"
	hutils "github.com/ava-labs/hypersdk/utils"
	"github.com/hyperblaze-labs/hyperblaze/actions"
	tconsts "github.com/hyperblaze-labs/hyperblaze/consts"
	"github.com/spf13/cobra"
)

var decimals = 6

var actionCmd = &cobra.Command{
	Use: "action",
	RunE: func(*cobra.Command, []string) error {
		return ErrMissingSubcommand
	},
}

var transferCmd = &cobra.Command{
	Use: "transfer",
	RunE: func(*cobra.Command, []string) error {
		ctx := context.Background()
		_, priv, factory, cli, bcli, ws, err := handler.DefaultActor()
		if err != nil {
			return err
		}

		assetID, err := handler.Root().PromptAsset("assetID", true)
		if err != nil {
			return err
		}

		_, decimals, balance, _, err := handler.GetAssetInfo(ctx, bcli, priv.Address, assetID, true)
		if balance == 0 || err != nil {
			return err
		}

		// Select recipient
		recipient, err := handler.Root().PromptAddress("recipient")
		if err != nil {
			return err
		}

		// Select amount
		amount, err := handler.Root().PromptAmount("amount", decimals, balance, nil)
		if err != nil {
			return err
		}

		// Confirm action
		cont, err := handler.Root().PromptContinue()
		if !cont || err != nil {
			return err
		}

		// Generate transaction
		_, _, err = sendAndWait(ctx, []chain.Action{&actions.Transfer{
			To:    recipient,
			Value: amount,
		}}, cli, bcli, ws, factory, true)
		return err
	},
}
var createAssetCmd = &cobra.Command{
	Use: "create-asset",
	RunE: func(*cobra.Command, []string) error {
		ctx := context.Background()
		_, _, factory, cli, bcli, ws, err := handler.DefaultActor()
		if err != nil {
			return err
		}

		// Add symbol to token
		symbol, err := handler.Root().PromptString("symbol", 1, actions.MaxSymbolSize)
		if err != nil {
			return err
		}

		// Add decimal to token
		decimals, err := handler.Root().PromptInt("decimals", actions.MaxDecimals)
		if err != nil {
			return err
		}

		// Add metadata to token
		metadata, err := handler.Root().PromptString("metadata", 1, actions.MaxMetadataSize)
		if err != nil {
			return err
		}

		// Confirm action
		cont, err := handler.Root().PromptContinue()
		if !cont || err != nil {
			return err
		}

		// Generate transaction
		_, txID, err := sendAndWait(ctx, []chain.Action{&actions.CreateAsset{
			Symbol:   []byte(symbol),
			Decimals: uint8(decimals), // already constrain above to prevent overflow
			Metadata: []byte(metadata),
		}}, cli, bcli, ws, factory, true)

		if err != nil {
			return err
		}

		// Print assetID
		assetID := chain.CreateActionID(txID, 0)
		hutils.Outf("{{green}}assetID:{{/}} %s\n", assetID)

		return err
	},
}

var mintAssetCmd = &cobra.Command{
	Use: "mint-asset",
	RunE: func(*cobra.Command, []string) error {
		ctx := context.Background()
		_, priv, factory, cli, bcli, ws, err := handler.DefaultActor()
		if err != nil {
			return err
		}

		// Select token to mint
		assetID, err := handler.Root().PromptAsset("assetID", false)
		if err != nil {
			return err
		}
		exists, symbol, decimals, metadata, supply, owner, err := bcli.Asset(ctx, assetID, false)
		if err != nil {
			return err
		}
		if !exists {
			hutils.Outf("{{red}}%s does not exist{{/}}\n", assetID)
			hutils.Outf("{{red}}exiting...{{/}}\n")
			return nil
		}

		if owner != codec.MustAddressBech32(tconsts.HRP, priv.Address) {
			hutils.Outf("{{red}}%s is the owner of %s, you are not{{/}}\n", owner, assetID)
			hutils.Outf("{{red}}exiting...{{/}}\n")
			return nil
		}
		hutils.Outf(
			"{{yellow}}symbol:{{/}} %s {{yellow}}decimals:{{/}} %s {{yellow}}metadata:{{/}} %s {{yellow}}supply:{{/}} %d\n",
			string(symbol),
			decimals,
			string(metadata),
			supply,
		)

		// Select recipient
		recipient, err := handler.Root().PromptAddress("recipient")
		if err != nil {
			return err
		}

		// Select amount
		amount, err := handler.Root().PromptAmount("amount", decimals, math.MaxUint64, nil)
		if err != nil {
			return err
		}

		// Confirm action
		cont, err := handler.Root().PromptContinue()
		if !cont || err != nil {
			return err
		}

		// Generate transaction
		_, _, err = sendAndWait(ctx, []chain.Action{&actions.MintAsset{
			Asset: assetID,
			To:    recipient,
			Value: amount,
		}}, cli, bcli, ws, factory, true)
		return err
	},
}

var createOrderCmd = &cobra.Command{
	Use: "create-limit-order",
	RunE: func(*cobra.Command, []string) error {
		ctx := context.Background()
		_, priv, factory, cli, bcli, ws, err := handler.DefaultActor()
		if err != nil {
			return err
		}

		// Select base token
		baseId, err := handler.Root().PromptID("baseId")
		if err != nil {
			return err
		}

		// Select quote token
		quoteId, err := handler.Root().PromptID("quoteId")
		if err != nil {
			return err
		}

		_, decimals, balance, _, err := handler.GetAssetInfo(ctx, bcli, priv.Address, quoteId, true)
		if balance == 0 || err != nil {
			return err
		}

		// Select base amount
		amount, err := handler.Root().PromptAmount("amount", decimals, consts.MaxUint64, nil)
		if err != nil {
			return err
		}

		// Select price
		price, err := handler.Root().PromptAmount("price", decimals, balance, nil)
		if err != nil {
			return err
		}

		// Select Side
		side, err := handler.Root().PromptBool("side")
		if err != nil {
			return err
		}

		// Confirm action
		cont, err := handler.Root().PromptContinue()
		if !cont || err != nil {
			return err
		}

		// Generate transaction
		_, _, err = sendAndWait(ctx, []chain.Action{&actions.CreateLimitOrder{
			BaseId:     baseId,
			QuoteId:    quoteId,
			BaseAmount: amount,
			Price:      price,
			Side:       side,
		}}, cli, bcli, ws, factory, true)
		return err
	},
}

var createOrderbookCmd = &cobra.Command{
	Use: "create-orderbook",
	RunE: func(*cobra.Command, []string) error {
		ctx := context.Background()
		_, _, factory, cli, bcli, ws, err := handler.DefaultActor()
		if err != nil {
			return err
		}

		// Base
		baseId, err := handler.Root().PromptID("baseId")
		if err != nil {
			return err
		}

		// Quote
		quoteId, err := handler.Root().PromptID("quoteId")
		if err != nil {
			return err
		}

		// Seats Size
		seatsSize, err := handler.Root().PromptAmount("seatsSize", 0, math.MaxUint64, nil)
		if err != nil {
			return err
		}

		// Book Size
		bookSize, err := handler.Root().PromptAmount("bookSize", 0, math.MaxUint64, nil)

		// Confirm action
		cont, err := handler.Root().PromptContinue()
		if !cont || err != nil {
			return err
		}

		// Generate transaction
		_, _, err = sendAndWait(ctx, []chain.Action{&actions.CreateOrderBook{
			BaseId:    baseId,
			QuoteId:   quoteId,
			SeatsSize: seatsSize,
			BookSize:  bookSize,
		}}, cli, bcli, ws, factory, true)
		return err
	},
}

var createSeatCmd = &cobra.Command{
	Use: "create-seat",
	RunE: func(*cobra.Command, []string) error {
		ctx := context.Background()
		_, _, factory, cli, bcli, ws, err := handler.DefaultActor()
		if err != nil {
			return err
		}

		// Base
		baseId, err := handler.Root().PromptID("baseId")
		if err != nil {
			return err
		}

		// Quote
		quoteId, err := handler.Root().PromptID("quoteId")
		if err != nil {
			return err
		}

		// Confirm action
		cont, err := handler.Root().PromptContinue()
		if !cont || err != nil {
			return err
		}

		// Generate transaction
		_, _, err = sendAndWait(ctx, []chain.Action{&actions.CreateSeat{
			BaseId:  baseId,
			QuoteId: quoteId,
		}}, cli, bcli, ws, factory, true)
		return err
	},
}

var setupCmd = &cobra.Command{
	Use: "setup",
	RunE: func(*cobra.Command, []string) error {
		ctx := context.Background()
		_, priv, factory, cli, bcli, ws, err := handler.DefaultActor()
		if err != nil {
			return err
		}

		// Send HYPE to faucet
		hype, _ := ids.FromString("11111111111111111111111111111111LpoYY")
		faucet, _ := codec.ParseAddressBech32(tconsts.HRP, "token1qp5talvqpdlgrwavq0z4sqfeeqy3wjhqawklr4qkt59u3draye2p7es3my9")
		_, _, err = sendAndWait(ctx, []chain.Action{&actions.Transfer{
			To:    faucet,
			Asset: hype,
			Value: 1e15,
		}}, cli, bcli, ws, factory, true)

		// YOLO
		_, txID, err := sendAndWait(ctx, []chain.Action{&actions.CreateAsset{
			Symbol:   []byte("YOLO"),
			Decimals: uint8(decimals), // already constrain above to prevent overflow
			Metadata: []byte("Yolo Token"),
		}}, cli, bcli, ws, factory, true)

		if err != nil {
			return err
		}
		assetIDTest := chain.CreateActionID(txID, 0)
		hutils.Outf("{{green}}YOLO  assetID:{{/}} %s\n", assetIDTest)

		// USDC
		_, txID, err = sendAndWait(ctx, []chain.Action{&actions.CreateAsset{
			Symbol:   []byte("USDC"),
			Decimals: uint8(decimals), // already constrain above to prevent overflow
			Metadata: []byte("USDC"),
		}}, cli, bcli, ws, factory, true)

		if err != nil {
			return err
		}
		assetIDTest2 := chain.CreateActionID(txID, 0)
		hutils.Outf("{{green}}USDC assetID:{{/}} %s\n", assetIDTest2)

		recipient := priv.Address

		// Mint TEST
		_, _, err = sendAndWait(ctx, []chain.Action{&actions.MintAsset{
			Asset: assetIDTest,
			To:    recipient,
			Value: 1000000000000000000,
		}}, cli, bcli, ws, factory, true)

		// Mint TEST2
		_, _, err = sendAndWait(ctx, []chain.Action{&actions.MintAsset{
			Asset: assetIDTest2,
			To:    recipient,
			Value: 1000000000000000000,
		}}, cli, bcli, ws, factory, true)

		// Send YOLO to faucet
		_, _, err = sendAndWait(ctx, []chain.Action{&actions.Transfer{
			To:    faucet,
			Asset: assetIDTest,
			Value: 1e15,
		}}, cli, bcli, ws, factory, true)

		// Send USDC to faucet
		_, _, err = sendAndWait(ctx, []chain.Action{&actions.Transfer{
			To:    faucet,
			Asset: assetIDTest2,
			Value: 1e15,
		}}, cli, bcli, ws, factory, true)

		// Create Orderbook
		_, _, err = sendAndWait(ctx, []chain.Action{&actions.CreateOrderBook{
			BaseId:    assetIDTest,
			QuoteId:   assetIDTest2,
			SeatsSize: 200,
			BookSize:  200,
		}}, cli, bcli, ws, factory, true)

		// Create seat
		_, _, err = sendAndWait(ctx, []chain.Action{&actions.CreateSeat{
			BaseId:  assetIDTest,
			QuoteId: assetIDTest2,
		}}, cli, bcli, ws, factory, true)

		return err
	},
}

var fillOrderbookCmd = &cobra.Command{
	Use: "fill-orderbook",
	RunE: func(*cobra.Command, []string) error {
		ctx := context.Background()
		_, _, factory, cli, bcli, ws, err := handler.DefaultActor()
		if err != nil {
			return err
		}

		// Base
		baseId, err := handler.Root().PromptID("baseId")
		if err != nil {
			return err
		}

		// Quote
		quoteId, err := handler.Root().PromptID("quoteId")
		if err != nil {
			return err
		}

		// Create orderbook
		price := 1.092

		for i := 1; i <= 100; i++ {
			index := float64(i)

			bidAmount := rand.Uint64N(100)
			bidPrice := price - (price * index / 1000)
			askAmount := rand.Uint64N(100)
			askPrice := price + (price * index / 1000)

			// Bid
			_, _, err = sendAndWait(ctx, []chain.Action{&actions.CreateLimitOrder{
				BaseId:     baseId,
				QuoteId:    quoteId,
				BaseAmount: bidAmount * 1e6,
				Price:      uint64(math.Round(bidPrice * 1e6)),
				Side:       true,
			}}, cli, bcli, ws, factory, true)

			// Ask
			_, _, err = sendAndWait(ctx, []chain.Action{&actions.CreateLimitOrder{
				BaseId:     baseId,
				QuoteId:    quoteId,
				BaseAmount: askAmount * 1e6,
				Price:      uint64(math.Round(askPrice * 1e6)),
				Side:       false,
			}}, cli, bcli, ws, factory, true)
		}

		return nil
	},
}

var spamLimitOrderCmd = &cobra.Command{
	Use: "spam-limit-order",
	RunE: func(*cobra.Command, []string) error {
		ctx := context.Background()
		_, priv, factory, cli, bcli, ws, err := handler.DefaultActor()
		if err != nil {
			return err
		}

		// Select base token
		baseId, err := handler.Root().PromptID("baseId")
		if err != nil {
			return err
		}

		// Select quote token
		quoteId, err := handler.Root().PromptID("quoteId")
		if err != nil {
			return err
		}

		_, decimals, balance, _, err := handler.GetAssetInfo(ctx, bcli, priv.Address, quoteId, true)
		if balance == 0 || err != nil {
			return err
		}

		// Select price
		price, err := handler.Root().PromptAmount("price", decimals, consts.MaxUint64, nil)
		if err != nil {
			return err
		}

		// Select number of trades
		numTrades, err := handler.Root().PromptInt("number of trades", 1000000000)
		if err != nil {
			return err
		}

		// Confirm action
		cont, err := handler.Root().PromptContinue()
		if !cont || err != nil {
			return err
		}

		for i := 0; i < numTrades; i++ {
			// Random price adjustment -10% or +10%
			priceAdjustment := price
			if rand.Uint64N(2) == 0 {
				priceAdjustment = price * 9 / 10 // -10%
			} else {
				priceAdjustment = price * 11 / 10 // +10%
			}

			hutils.Outf("{{green}}price: %d\n", priceAdjustment)

			randomAmount := 1 + rand.Uint64N(50)

			hutils.Outf("{{blue}}amount: %d\n", randomAmount)

			side := rand.Uint64N(2) == 0

			// Create the order
			order := &actions.CreateLimitOrder{
				BaseId:     baseId,
				QuoteId:    quoteId,
				BaseAmount: uint64(randomAmount) * 1e6 * 10,
				Price:      priceAdjustment,
				Side:       side,
			}

			parser, err := bcli.Parser(ctx)
			if err != nil {
				return err
			}

			_, tx, _, err := cli.GenerateTransaction(ctx, parser, []chain.Action{order}, factory)
			if err != nil {
				return err
			}

			if err := ws.RegisterTx(tx); err != nil {
				return err
			}

			time.Sleep(250 * time.Millisecond)
		}
		return nil
	},
}
