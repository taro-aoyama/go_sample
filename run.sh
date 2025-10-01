#!/bin/bash

# 色の定義
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${BLUE}🚀 Go WebAssemblyサンプルプロジェクト${NC}"
echo ""

# ビルド
echo -e "${YELLOW}📦 ビルド中...${NC}"
./build.sh

if [ $? -ne 0 ]; then
    echo -e "${YELLOW}❌ ビルドに失敗しました${NC}"
    exit 1
fi

echo ""
echo -e "${GREEN}🌐 Webサーバーを起動します...${NC}"
echo ""

# サーバー起動
go run server.go
