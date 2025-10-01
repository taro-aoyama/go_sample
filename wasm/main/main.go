package main

import (
	"fmt"
	"syscall/js"
	"time"
)

// グローバル変数の例
var counter int = 0

// 単純な文字列を返す関数
func sayHello(this js.Value, args []js.Value) interface{} {
	return "Hello from Go WebAssembly!"
}

// 引数を受け取って処理する関数
func greet(this js.Value, args []js.Value) interface{} {
	if len(args) < 1 {
		return "名前を入力してください"
	}
	name := args[0].String()
	return fmt.Sprintf("こんにちは、%sさん！", name)
}

// 数値計算の例
func add(this js.Value, args []js.Value) interface{} {
	if len(args) < 2 {
		return 0
	}
	a := args[0].Int()
	b := args[1].Int()
	return a + b
}

// 配列を処理する例
func sumArray(this js.Value, args []js.Value) interface{} {
	if len(args) < 1 {
		return 0
	}

	arr := args[0]
	length := arr.Get("length").Int()
	sum := 0

	for i := 0; i < length; i++ {
		sum += arr.Index(i).Int()
	}

	return sum
}

// オブジェクトを返す例
func createPerson(this js.Value, args []js.Value) interface{} {
	if len(args) < 2 {
		return nil
	}

	name := args[0].String()
	age := args[1].Int()

	person := map[string]interface{}{
		"name": name,
		"age":  age,
		"greeting": fmt.Sprintf("私は%sです。%d歳です。", name, age),
	}

	return person
}

// DOM操作の例
func updateDOM(this js.Value, args []js.Value) interface{} {
	if len(args) < 2 {
		return nil
	}

	elementId := args[0].String()
	text := args[1].String()

	doc := js.Global().Get("document")
	element := doc.Call("getElementById", elementId)

	if element.IsNull() {
		return fmt.Sprintf("要素が見つかりません: %s", elementId)
	}

	element.Set("textContent", text)
	return "DOM更新完了"
}

// 非同期処理の例（コールバック）
func delayedGreeting(this js.Value, args []js.Value) interface{} {
	if len(args) < 1 {
		return nil
	}

	callback := args[0]

	go func() {
		time.Sleep(2 * time.Second)
		callback.Invoke(fmt.Sprintf("2秒後のメッセージです！現在時刻: %s", time.Now().Format("15:04:05")))
	}()

	return "処理を開始しました..."
}

// Promiseを返す例
func asyncOperation(this js.Value, args []js.Value) interface{} {
	handler := js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		resolve := args[0]
		_ = args[1] // reject (未使用だが必須)

		go func() {
			time.Sleep(1 * time.Second)

			result := map[string]interface{}{
				"success": true,
				"message": "非同期処理が完了しました",
				"time":    time.Now().Format("15:04:05"),
			}

			resolve.Invoke(result)
		}()

		return nil
	})

	promiseConstructor := js.Global().Get("Promise")
	return promiseConstructor.New(handler)
}

// カウンターの例（状態管理）
func incrementCounter(this js.Value, args []js.Value) interface{} {
	counter++
	return counter
}

func getCounter(this js.Value, args []js.Value) interface{} {
	return counter
}

func resetCounter(this js.Value, args []js.Value) interface{} {
	counter = 0
	return "カウンターをリセットしました"
}

// エラーハンドリングの例
func divideNumbers(this js.Value, args []js.Value) interface{} {
	if len(args) < 2 {
		return map[string]interface{}{
			"error": "2つの数値が必要です",
		}
	}

	a := args[0].Float()
	b := args[1].Float()

	if b == 0 {
		return map[string]interface{}{
			"error": "ゼロで除算できません",
		}
	}

	return map[string]interface{}{
		"result": a / b,
	}
}

// イベントリスナーの例
func setupEventListener(this js.Value, args []js.Value) interface{} {
	if len(args) < 2 {
		return "elementIdとeventTypeが必要です"
	}

	elementId := args[0].String()
	eventType := args[1].String()

	doc := js.Global().Get("document")
	element := doc.Call("getElementById", elementId)

	if element.IsNull() {
		return fmt.Sprintf("要素が見つかりません: %s", elementId)
	}

	cb := js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		_ = args[0] // event (未使用だが必須)
		fmt.Printf("イベント発火: %s\n", eventType)

		// コンソールにログ出力
		js.Global().Get("console").Call("log",
			fmt.Sprintf("Go: %sイベントが発生しました", eventType))

		return nil
	})

	element.Call("addEventListener", eventType, cb)

	return fmt.Sprintf("イベントリスナーを設定しました: %s on %s", eventType, elementId)
}

// JSON処理の例
func processJSON(this js.Value, args []js.Value) interface{} {
	if len(args) < 1 {
		return nil
	}

	jsonStr := args[0].String()

	// JavaScriptのJSON.parseを使用
	jsonObj := js.Global().Get("JSON").Call("parse", jsonStr)

	// データを処理
	name := jsonObj.Get("name").String()
	value := jsonObj.Get("value").Int()

	result := map[string]interface{}{
		"processed": true,
		"name":      name,
		"doubled":   value * 2,
		"message":   fmt.Sprintf("%sの値を2倍にしました: %d", name, value*2),
	}

	return result
}

// ローカルストレージへのアクセス例
func saveToLocalStorage(this js.Value, args []js.Value) interface{} {
	if len(args) < 2 {
		return "keyとvalueが必要です"
	}

	key := args[0].String()
	value := args[1].String()

	localStorage := js.Global().Get("localStorage")
	localStorage.Call("setItem", key, value)

	return fmt.Sprintf("保存しました: %s = %s", key, value)
}

func loadFromLocalStorage(this js.Value, args []js.Value) interface{} {
	if len(args) < 1 {
		return "keyが必要です"
	}

	key := args[0].String()
	localStorage := js.Global().Get("localStorage")
	value := localStorage.Call("getItem", key)

	if value.IsNull() {
		return fmt.Sprintf("キー '%s' が見つかりません", key)
	}

	return value.String()
}

// メイン関数
func main() {
	fmt.Println("Go WebAssembly初期化中...")

	// グローバルオブジェクトに関数を登録
	js.Global().Set("goSayHello", js.FuncOf(sayHello))
	js.Global().Set("goGreet", js.FuncOf(greet))
	js.Global().Set("goAdd", js.FuncOf(add))
	js.Global().Set("goSumArray", js.FuncOf(sumArray))
	js.Global().Set("goCreatePerson", js.FuncOf(createPerson))
	js.Global().Set("goUpdateDOM", js.FuncOf(updateDOM))
	js.Global().Set("goDelayedGreeting", js.FuncOf(delayedGreeting))
	js.Global().Set("goAsyncOperation", js.FuncOf(asyncOperation))
	js.Global().Set("goIncrementCounter", js.FuncOf(incrementCounter))
	js.Global().Set("goGetCounter", js.FuncOf(getCounter))
	js.Global().Set("goResetCounter", js.FuncOf(resetCounter))
	js.Global().Set("goDivideNumbers", js.FuncOf(divideNumbers))
	js.Global().Set("goSetupEventListener", js.FuncOf(setupEventListener))
	js.Global().Set("goProcessJSON", js.FuncOf(processJSON))
	js.Global().Set("goSaveToLocalStorage", js.FuncOf(saveToLocalStorage))
	js.Global().Set("goLoadFromLocalStorage", js.FuncOf(loadFromLocalStorage))

	fmt.Println("Go WebAssembly初期化完了！")

	// プログラムを終了させない
	<-make(chan bool)
}
