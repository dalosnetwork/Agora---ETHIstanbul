#!/bin/bash

echo "🔧 Generating Go bindings for smart contracts..."

# Create bindings directory
mkdir -p internal/contracts/generated

# Generate YellowOTC binding
echo "📄 Generating YellowOTC binding..."
cd ../contracts
forge build --silent

# Generate the binding
abigen --abi=out/YellowOTC.sol/YellowOTC.json --pkg=contracts --type=YellowOTC --out=../backend/internal/contracts/generated/yellowotc.go

# Generate ERC20 binding for test tokens
echo "📄 Generating ERC20 binding..."
abigen --abi=out/TestToken.sol/TestToken.json --pkg=contracts --type=TestToken --out=../backend/internal/contracts/generated/testtoken.go

echo "✅ Bindings generated successfully!"
