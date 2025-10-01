package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

func main() {
	port := "8080"
	if p := os.Getenv("PORT"); p != "" {
		port = p
	}

	// publicディレクトリを静的ファイルとして配信
	fs := http.FileServer(http.Dir("./public"))
	http.Handle("/", fs)

	// ログ出力
	addr := fmt.Sprintf(":%s", port)
	fmt.Printf("\n🚀 サーバー起動中...\n")
	fmt.Printf("📁 公開ディレクトリ: %s\n", getAbsPath("./public"))
	fmt.Printf("🌐 アクセスURL: http://localhost:%s\n", port)
	fmt.Printf("📝 サーバーを停止するには Ctrl+C を押してください\n\n")

	// サーバー起動
	log.Fatal(http.ListenAndServe(addr, nil))
}

func getAbsPath(path string) string {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return absPath
}
