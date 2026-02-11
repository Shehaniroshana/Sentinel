#!/bin/bash
# Sentinel Server Startup Script

# Set Go toolchain to auto-download required version
export GOTOOLCHAIN=auto

# Change to project directory
cd "$(dirname "$0")"

echo "🚀 Starting Sentinel Auth Service..."
echo "📝 Using Go toolchain: auto (will download Go 1.24 if needed)"
echo ""

# Run the server
go run cmd/server/main.go
