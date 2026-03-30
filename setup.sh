#!/bin/bash

set -e

echo "Installing Fisher Blockchain..."

# Репозитории
mkdir -p external

git clone https://github.com/cosmos/cosmos-sdk external/cosmos-sdk
git clone https://github.com/cometbft/cometbft external/cometbft
git clone https://github.com/CosmWasm/wasmd external/wasmd
git clone https://github.com/cosmos/ibc-go external/ibc-go
git clone https://github.com/cosmos/gaia external/gaia
git clone https://github.com/osmosis-labs/osmosis
git clone https://github.com/evmos/evmos
git clone https://github.com/Pendetot/Zen-Network
git clone https://github.com/elarsaks/Go-blockchain
git clone https://github.com/ethereum/go-ethereum
echo "Repositories loaded"

go mod tidy

echo "Build fisherd"
go build -o fisherd ./cmd/fisherd

echo "Init blockchain"
./fisherd init fisher-node --chain-id fisher-1

echo "DONE"
