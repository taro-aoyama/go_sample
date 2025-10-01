#!/bin/bash

echo "🔨 Go WebAssemblyプロジェクトをビルドしています..."

# 色の定義
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# WASMファイルをビルド
echo -e "${BLUE}📦 WASMファイルをコンパイル中...${NC}"
GOOS=js GOARCH=wasm go build -o public/main.wasm wasm/main/main.go

if [ $? -ne 0 ]; then
    echo -e "${YELLOW}❌ ビルドに失敗しました${NC}"
    exit 1
fi

# wasm_exec.jsをコピー
echo -e "${BLUE}📄 wasm_exec.jsをコピー中...${NC}"
cp "$(go env GOROOT)/misc/wasm/wasm_exec.js" public/

if [ $? -ne 0 ]; then
    echo -e "${YELLOW}⚠️  wasm_exec.jsのコピーに失敗しました${NC}"
    exit 1
fi

echo -e "${GREEN}✅ ビルド完了！${NC}"
echo ""
echo -e "${GREEN}🚀 サーバーを起動するには以下を実行してください:${NC}"
echo -e "${BLUE}   go run server.go${NC}"
echo ""
echo -e "${GREEN}または、直接起動スクリプトを実行:${NC}"
echo -e "${BLUE}   ./run.sh${NC}"
echo ""
