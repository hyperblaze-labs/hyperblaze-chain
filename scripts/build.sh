#!/usr/bin/env bash
# Copyright (C) 2023, Ava Labs, Inc. All rights reserved.
# See the file LICENSE for licensing terms.

set -o errexit
set -o nounset
set -o pipefail

# Set the CGO flags to use the portable version of BLST
#
# We use "export" here instead of just setting a bash variable because we need
# to pass this flag to all child processes spawned by the shell.
export CGO_CFLAGS="-O -D__BLST_PORTABLE__"

# Root directory
HYPERBLAZEVM_PATH=$(
    cd "$(dirname "${BASH_SOURCE[0]}")"
    cd .. && pwd
)

if [[ $# -eq 1 ]]; then
    BINARY_DIR=$(cd "$(dirname "$1")" && pwd)
    BINARY_FNAME=$(basename "$1")
    BINARY_PATH=$BINARY_DIR/$BINARY_FNAME
elif [[ $# -eq 0 ]]; then
    # Set default binary directory location
    name="tHBYNu8ikqo4MWMHehC9iKB9mR5tB3DWzbkYmTfe9buWQ5GZ8"
    BINARY_PATH=$HYPERBLAZEVM_PATH/build/$name
else
    echo "Invalid arguments to build hyperblazevm. Requires zero (default location) or one argument to specify binary location."
    exit 1
fi

cd "$HYPERBLAZEVM_PATH"

echo "Building hyperblazevm in $BINARY_PATH"
mkdir -p "$(dirname "$BINARY_PATH")"
go build -o "$BINARY_PATH" ./cmd/hyperblazevm

CLI_PATH=$HYPERBLAZEVM_PATH/build/hyper-cli
echo "Building hyper-cli in $CLI_PATH"
mkdir -p "$(dirname "$CLI_PATH")"
go build -o "$CLI_PATH" ./cmd/hyper-cli

FAUCET_PATH=$HYPERBLAZEVM_PATH/build/token-faucet
echo "Building token-faucet in $FAUCET_PATH"
mkdir -p "$(dirname "$FAUCET_PATH")"
go build -o "$FAUCET_PATH" ./cmd/token-faucet