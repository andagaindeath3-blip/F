#!/bin/bash
echo "🔧 Initializing Fisher Protocol..."
go mod download
go build -o fisherd
echo "✅ Done! Run ./start.sh to start the node"
