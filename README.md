# Go WebAssembly 学習サンプルプロジェクト

Go言語でWebAssembly（WASM）を学ぶための包括的なサンプルプロジェクトです。基本的な機能から実践的なユースケースまで、13種類のサンプルを用意しています。

## 🎯 このプロジェクトで学べること

- ✅ **基本的な関数呼び出し**: GoからJavaScriptへの関数公開方法
- ✅ **引数の受け渡し**: JavaScript ↔ Go間のデータ型変換
- ✅ **数値計算**: 数値データの処理
- ✅ **配列処理**: JavaScript配列をGoで扱う方法
- ✅ **オブジェクト操作**: オブジェクトの作成と返却
- ✅ **DOM操作**: GoからHTMLを直接操作
- ✅ **非同期処理**: ゴルーチンとコールバック
- ✅ **Promise**: 非同期処理のPromise対応
- ✅ **状態管理**: Go側でのグローバル状態管理
- ✅ **エラーハンドリング**: 適切なエラー処理の実装
- ✅ **イベントリスナー**: ブラウザイベントのハンドリング
- ✅ **JSON処理**: JSONデータの扱い方
- ✅ **LocalStorage**: ブラウザAPIへのアクセス

## 📁 プロジェクト構造

```
go_sample/
├── wasm/
│   └── main/
│       └── main.go          # WebAssemblyメインプログラム
├── public/
│   ├── index.html           # UIとサンプルデモ
│   ├── app.js               # JavaScript側の処理
│   ├── main.wasm            # コンパイル済みWASMファイル（ビルド後）
│   └── wasm_exec.js         # Go提供のWASMローダー（ビルド後）
├── server.go                # 開発用Webサーバー
├── build.sh                 # ビルドスクリプト
├── run.sh                   # ビルド＆実行スクリプト
└── README.md                # このファイル
```

## 🚀 クイックスタート

### 必要な環境

- Go 1.16以上
- モダンブラウザ（Chrome, Firefox, Safari, Edge等）

### 1. ビルドと実行（一括）

```bash
./run.sh
```

### 2. 個別実行

#### ビルドのみ
```bash
./build.sh
```

#### サーバー起動のみ
```bash
go run server.go
```

### 3. ブラウザでアクセス

```
http://localhost:8080
```

ブラウザで上記URLを開くと、13種類のサンプルが実行できるインタラクティブなUIが表示されます。

## 📚 サンプル詳細

### 1. 基本的な関数呼び出し
```javascript
// JavaScript側
const result = goSayHello();
```

```go
// Go側
func sayHello(this js.Value, args []js.Value) interface{} {
    return "Hello from Go WebAssembly!"
}
```

### 2. 引数付き関数
```javascript
const result = goGreet("太郎");
```

```go
func greet(this js.Value, args []js.Value) interface{} {
    name := args[0].String()
    return fmt.Sprintf("こんにちは、%sさん！", name)
}
```

### 3. 数値計算
```javascript
const result = goAdd(10, 20); // 30
```

### 4. 配列処理
```javascript
const sum = goSumArray([1, 2, 3, 4, 5]); // 15
```

### 5. オブジェクト返却
```javascript
const person = goCreatePerson("山田太郎", 25);
// { name: "山田太郎", age: 25, greeting: "私は山田太郎です。25歳です。" }
```

### 6. DOM操作
```javascript
goUpdateDOM("elementId", "新しいテキスト");
```

### 7. 非同期処理（コールバック）
```javascript
goDelayedGreeting((message) => {
    console.log(message);
});
```

### 8. Promise
```javascript
const result = await goAsyncOperation();
```

### 9. 状態管理（カウンター）
```javascript
goIncrementCounter(); // カウンターを増やす
const count = goGetCounter(); // 現在の値を取得
goResetCounter(); // リセット
```

### 10. エラーハンドリング
```javascript
const result = goDivideNumbers(10, 2);
if (result.error) {
    console.error(result.error);
} else {
    console.log(result.result);
}
```

### 11. イベントリスナー
```javascript
goSetupEventListener("buttonId", "click");
```

### 12. JSON処理
```javascript
const jsonString = JSON.stringify({ name: "test", value: 42 });
const result = goProcessJSON(jsonString);
```

### 13. LocalStorage
```javascript
goSaveToLocalStorage("myKey", "myValue");
const value = goLoadFromLocalStorage("myKey");
```

## 🔧 開発のポイント

### WASMのビルド方法

```bash
GOOS=js GOARCH=wasm go build -o public/main.wasm wasm/main/main.go
```

### wasm_exec.jsのコピー

```bash
cp "$(go env GOROOT)/misc/wasm/wasm_exec.js" public/
```

### 関数をJavaScriptに公開

```go
js.Global().Set("関数名", js.FuncOf(Go関数))
```

### JavaScript → Goの型変換

```go
// 文字列
str := args[0].String()

// 整数
num := args[0].Int()

// 浮動小数点数
float := args[0].Float()

// 配列の長さ取得
length := arr.Get("length").Int()

// 配列の要素アクセス
value := arr.Index(i).Int()
```

### Go → JavaScriptの値返却

```go
// プリミティブ型
return "文字列"
return 123
return true

// オブジェクト（map）
return map[string]interface{}{
    "key": "value",
    "number": 42,
}
```

### DOMアクセス

```go
doc := js.Global().Get("document")
element := doc.Call("getElementById", "myElement")
element.Set("textContent", "新しいテキスト")
```

### 非同期処理（ゴルーチン）

```go
go func() {
    time.Sleep(2 * time.Second)
    callback.Invoke("処理完了")
}()
```

### Promiseの作成

```go
handler := js.FuncOf(func(this js.Value, args []js.Value) interface{} {
    resolve := args[0]
    go func() {
        // 非同期処理
        resolve.Invoke(結果)
    }()
    return nil
})

promiseConstructor := js.Global().Get("Promise")
return promiseConstructor.New(handler)
```

## 🎨 カスタマイズ

### 新しい関数を追加する

1. [wasm/main/main.go](wasm/main/main.go)に新しい関数を追加
2. `main()`関数内で`js.Global().Set()`で公開
3. [public/app.js](public/app.js)にJavaScript側の呼び出しコードを追加
4. [public/index.html](public/index.html)にUIを追加

### サーバーのポート変更

```bash
PORT=3000 go run server.go
```

または、[server.go](server.go)を直接編集してください。

## 🐛 トラブルシューティング

### WASMが読み込めない

- `build.sh`を実行してビルドしているか確認
- `public/main.wasm`と`public/wasm_exec.js`が存在するか確認

### 関数が見つからない

- ブラウザのコンソールで`goSayHello`などの関数が定義されているか確認
- WASMの初期化が完了しているか確認（ページ上部のステータス表示）

### ブラウザのコンソールエラー

- F12で開発者ツールを開き、Consoleタブでエラーメッセージを確認
- NetworkタブでWASMファイルが正しく読み込まれているか確認

## 📖 参考資料

- [Go WebAssembly公式ドキュメント](https://github.com/golang/go/wiki/WebAssembly)
- [syscall/js パッケージ](https://pkg.go.dev/syscall/js)
- [WebAssembly仕様](https://webassembly.org/)

## 🤝 コントリビューション

改善提案やバグ報告は歓迎します！

## 📄 ライセンス

MIT License

---

Happy coding with Go and WebAssembly! 🚀
