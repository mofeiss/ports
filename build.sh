#!/bin/bash

# 创建输出目录
mkdir -p build

echo "Building server..."
# Mac 版本
GOOS=darwin GOARCH=amd64 go build -o build/ports-server-mac ./cmd/server
# Linux 版本
GOOS=linux GOARCH=amd64 go build -o build/ports-server-linux ./cmd/server
# Windows 版本
GOOS=windows GOARCH=amd64 go build -o build/ports-server.exe ./cmd/server

echo "Building client..."
# Mac 版本
GOOS=darwin GOARCH=amd64 go build -o build/ports-client-mac ./cmd/client
# Linux 版本
GOOS=linux GOARCH=amd64 go build -o build/ports-client-linux ./cmd/client
# arm Linux版本
GOOS=linux GOARCH=arm64 go build -o build/ports-client-arm64 ./cmd/client
# Windows 版本
GOOS=windows GOARCH=amd64 go build -o build/ports-client.exe ./cmd/client

echo "Setting execute permissions..."
chmod +x build/ports-server-mac
chmod +x build/ports-server-linux
chmod +x build/ports-client-mac
chmod +x build/ports-client-linux
chmod +x build/ports-client-arm64

echo "Done! Built files are in the build directory:"
ls -lh build/
