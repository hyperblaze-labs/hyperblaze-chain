package main

import (
	"context"
	"fmt"
	"os"

	"github.com/ava-labs/avalanchego/utils/logging"
	"github.com/ava-labs/avalanchego/utils/ulimit"
	"github.com/ava-labs/avalanchego/vms/rpcchainvm"
	"github.com/spf13/cobra"

	"github.com/hyperblaze-labs/hyperblaze/cmd/hyperblazevm/version"
	"github.com/hyperblaze-labs/hyperblaze/controller"
)

var rootCmd = &cobra.Command{
	Use:        "hyperblazevm",
	Short:      "BaseVM agent",
	SuggestFor: []string{"hyperblazevm"},
	RunE:       runFunc,
}

func init() {
	cobra.EnablePrefixMatching = true
}

func init() {
	rootCmd.AddCommand(
		version.NewCommand(),
	)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "hyperblazevm failed %v\n", err)
		os.Exit(1)
	}
	os.Exit(0)
}

func runFunc(*cobra.Command, []string) error {
	if err := ulimit.Set(ulimit.DefaultFDLimit, logging.NoLog{}); err != nil {
		return fmt.Errorf("%w: failed to set fd limit correctly", err)
	}

	controller, err := controller.New()
	if err != nil {
		return fmt.Errorf("failed to initialize controller: %w", err)
	}

	return rpcchainvm.Serve(context.TODO(), controller)
}
