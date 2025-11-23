package controller

import (
	"context"

	"github.com/ava-labs/hypersdk/chain"
	"github.com/ava-labs/hypersdk/extension/indexer"
	"github.com/hyperblaze-labs/hyperblaze/actions"
)

var _ indexer.SuccessfulTxSubscriber = (*actionHandler)(nil)

type actionHandler struct {
	c *Controller
}

func (a *actionHandler) Accepted(_ context.Context, tx *chain.Transaction, _ *chain.Result) error {
	for _, action := range tx.Actions {
		switch action.(type) { //nolint:gocritic
		case *actions.Transfer:
			a.c.metrics.transfer.Inc()
		}
	}
	return nil
}
