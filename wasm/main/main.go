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

// ========================
// ゲーム実装
// ========================

// インベーダーゲーム
type InvaderGame struct {
	playerX    int
	invaders   [][]bool
	bullets    []Bullet
	score      int
	gameOver   bool
	invaderDir int
}

type Bullet struct {
	x, y      int
	direction int // 1: up (player), -1: down (enemy)
}

var invaderGame *InvaderGame

func initInvaderGame(this js.Value, args []js.Value) interface{} {
	invaderGame = &InvaderGame{
		playerX:    200,
		invaders:   make([][]bool, 5),
		bullets:    make([]Bullet, 0),
		score:      0,
		gameOver:   false,
		invaderDir: 1,
	}

	// インベーダーを初期化（5行×10列）
	for i := 0; i < 5; i++ {
		invaderGame.invaders[i] = make([]bool, 10)
		for j := 0; j < 10; j++ {
			invaderGame.invaders[i][j] = true
		}
	}

	return "OK"
}

func updateInvaderGame(this js.Value, args []js.Value) interface{} {
	if invaderGame == nil {
		return map[string]interface{}{
			"gameOver": true,
			"score":    0,
		}
	}
	if invaderGame.gameOver {
		return map[string]interface{}{
			"gameOver": true,
			"score":    invaderGame.score,
		}
	}

	// インベーダーを移動
	needMoveDown := false
	for i := 0; i < 5; i++ {
		for j := 0; j < 10; j++ {
			if invaderGame.invaders[i][j] {
				newX := j*40 + 20 + invaderGame.invaderDir*2
				if newX <= 0 || newX >= 400 {
					needMoveDown = true
				}
			}
		}
	}

	if needMoveDown {
		invaderGame.invaderDir *= -1
	}

	// 弾を移動
	newBullets := make([]Bullet, 0)
	for _, bullet := range invaderGame.bullets {
		bullet.y -= bullet.direction * 5 // 上方向が減少

		// 画面外チェック
		if bullet.y < 0 || bullet.y > 400 {
			continue
		}

		// 衝突判定
		hit := false
		if bullet.direction == 1 { // プレイヤーの弾
			for i := 0; i < 5; i++ {
				for j := 0; j < 10; j++ {
					if invaderGame.invaders[i][j] {
						invX := j*40 + 20
						invY := i*30 + 30
						if abs(bullet.x-invX) < 20 && abs(bullet.y-invY) < 15 {
							invaderGame.invaders[i][j] = false
							invaderGame.score += 10
							hit = true
							break
						}
					}
				}
				if hit {
					break
				}
			}
		}

		if !hit {
			newBullets = append(newBullets, bullet)
		}
	}
	invaderGame.bullets = newBullets

	// ゲームオーバー判定
	allDestroyed := true
	for i := 0; i < 5; i++ {
		for j := 0; j < 10; j++ {
			if invaderGame.invaders[i][j] {
				allDestroyed = false
				if i*30+30 > 350 {
					invaderGame.gameOver = true
				}
			}
		}
	}

	if allDestroyed {
		invaderGame.gameOver = true
	}

	// 配列をフラット化
	invadersFlat := make([]interface{}, 0)
	for i := 0; i < 5; i++ {
		row := make([]interface{}, 10)
		for j := 0; j < 10; j++ {
			row[j] = invaderGame.invaders[i][j]
		}
		invadersFlat = append(invadersFlat, row)
	}

	bulletsFlat := make([]interface{}, len(invaderGame.bullets))
	for i, b := range invaderGame.bullets {
		bulletsFlat[i] = map[string]interface{}{
			"x":         b.x,
			"y":         b.y,
			"direction": b.direction,
		}
	}

	return map[string]interface{}{
		"invaders": invadersFlat,
		"bullets":  bulletsFlat,
		"playerX":  invaderGame.playerX,
		"score":    invaderGame.score,
		"gameOver": invaderGame.gameOver,
	}
}

func moveInvaderPlayer(this js.Value, args []js.Value) interface{} {
	if invaderGame == nil {
		return "ゲームが初期化されていません"
	}
	if len(args) < 1 {
		return "引数が不足しています"
	}

	direction := args[0].String()
	if direction == "left" && invaderGame.playerX > 20 {
		invaderGame.playerX -= 10
	} else if direction == "right" && invaderGame.playerX < 380 {
		invaderGame.playerX += 10
	}

	return invaderGame.playerX
}

func shootInvaderBullet(this js.Value, args []js.Value) interface{} {
	if invaderGame == nil {
		return "ゲームが初期化されていません"
	}

	invaderGame.bullets = append(invaderGame.bullets, Bullet{
		x:         invaderGame.playerX,
		y:         360,
		direction: 1,
	})

	return "発射！"
}

// ブロック崩し
type BreakoutGame struct {
	paddleX   int
	ballX     int
	ballY     int
	ballDX    int
	ballDY    int
	blocks    [][]bool
	score     int
	gameOver  bool
	gameClear bool
}

var breakoutGame *BreakoutGame

func initBreakoutGame(this js.Value, args []js.Value) interface{} {
	breakoutGame = &BreakoutGame{
		paddleX:   175,
		ballX:     200,
		ballY:     300,
		ballDX:    3,
		ballDY:    -3,
		blocks:    make([][]bool, 5),
		score:     0,
		gameOver:  false,
		gameClear: false,
	}

	// ブロックを初期化
	for i := 0; i < 5; i++ {
		breakoutGame.blocks[i] = make([]bool, 10)
		for j := 0; j < 10; j++ {
			breakoutGame.blocks[i][j] = true
		}
	}

	return "OK"
}

func updateBreakoutGame(this js.Value, args []js.Value) interface{} {
	if breakoutGame == nil {
		return map[string]interface{}{
			"gameOver":  true,
			"gameClear": false,
			"score":     0,
		}
	}
	if breakoutGame.gameOver || breakoutGame.gameClear {
		return map[string]interface{}{
			"gameOver":  breakoutGame.gameOver,
			"gameClear": breakoutGame.gameClear,
			"score":     breakoutGame.score,
		}
	}

	// ボールを移動
	breakoutGame.ballX += breakoutGame.ballDX
	breakoutGame.ballY += breakoutGame.ballDY

	// 壁との衝突
	if breakoutGame.ballX <= 5 || breakoutGame.ballX >= 395 {
		breakoutGame.ballDX *= -1
	}
	if breakoutGame.ballY <= 5 {
		breakoutGame.ballDY *= -1
	}

	// パドルとの衝突
	if breakoutGame.ballY >= 360 && breakoutGame.ballY <= 370 {
		if breakoutGame.ballX >= breakoutGame.paddleX-25 && breakoutGame.ballX <= breakoutGame.paddleX+25 {
			breakoutGame.ballDY *= -1
			// パドルの端に当たった場合、角度を変える
			offset := breakoutGame.ballX - breakoutGame.paddleX
			breakoutGame.ballDX = offset / 5
		}
	}

	// 画面下に落ちた
	if breakoutGame.ballY > 400 {
		breakoutGame.gameOver = true
	}

	// ブロックとの衝突
	for i := 0; i < 5; i++ {
		for j := 0; j < 10; j++ {
			if breakoutGame.blocks[i][j] {
				blockX := j*40 + 20
				blockY := i*25 + 30
				if abs(breakoutGame.ballX-blockX) < 25 && abs(breakoutGame.ballY-blockY) < 17 {
					breakoutGame.blocks[i][j] = false
					breakoutGame.ballDY *= -1
					breakoutGame.score += 10
				}
			}
		}
	}

	// クリア判定
	allDestroyed := true
	for i := 0; i < 5; i++ {
		for j := 0; j < 10; j++ {
			if breakoutGame.blocks[i][j] {
				allDestroyed = false
			}
		}
	}
	if allDestroyed {
		breakoutGame.gameClear = true
	}

	// 配列をフラット化
	blocksFlat := make([]interface{}, 0)
	for i := 0; i < 5; i++ {
		row := make([]interface{}, 10)
		for j := 0; j < 10; j++ {
			row[j] = breakoutGame.blocks[i][j]
		}
		blocksFlat = append(blocksFlat, row)
	}

	return map[string]interface{}{
		"paddleX":   breakoutGame.paddleX,
		"ballX":     breakoutGame.ballX,
		"ballY":     breakoutGame.ballY,
		"blocks":    blocksFlat,
		"score":     breakoutGame.score,
		"gameOver":  breakoutGame.gameOver,
		"gameClear": breakoutGame.gameClear,
	}
}

func moveBreakoutPaddle(this js.Value, args []js.Value) interface{} {
	if breakoutGame == nil {
		return "ゲームが初期化されていません"
	}
	if len(args) < 1 {
		return "引数が不足しています"
	}

	direction := args[0].String()
	if direction == "left" && breakoutGame.paddleX > 30 {
		breakoutGame.paddleX -= 15
	} else if direction == "right" && breakoutGame.paddleX < 370 {
		breakoutGame.paddleX += 15
	}

	return breakoutGame.paddleX
}

// テトリス
type TetrisGame struct {
	board       [][]int
	currentX    int
	currentY    int
	currentType int
	rotation    int
	score       int
	gameOver    bool
}

var tetrisGame *TetrisGame

// テトロミノの形状（type, rotation, y, x）
var tetrominos = [][][][]int{
	// I
	{
		{{0, 0, 0, 0}, {1, 1, 1, 1}, {0, 0, 0, 0}, {0, 0, 0, 0}},
		{{0, 0, 1, 0}, {0, 0, 1, 0}, {0, 0, 1, 0}, {0, 0, 1, 0}},
		{{0, 0, 0, 0}, {0, 0, 0, 0}, {1, 1, 1, 1}, {0, 0, 0, 0}},
		{{0, 1, 0, 0}, {0, 1, 0, 0}, {0, 1, 0, 0}, {0, 1, 0, 0}},
	},
	// O
	{
		{{1, 1}, {1, 1}},
		{{1, 1}, {1, 1}},
		{{1, 1}, {1, 1}},
		{{1, 1}, {1, 1}},
	},
	// T
	{
		{{0, 1, 0}, {1, 1, 1}, {0, 0, 0}},
		{{0, 1, 0}, {0, 1, 1}, {0, 1, 0}},
		{{0, 0, 0}, {1, 1, 1}, {0, 1, 0}},
		{{0, 1, 0}, {1, 1, 0}, {0, 1, 0}},
	},
	// L
	{
		{{1, 0, 0}, {1, 1, 1}, {0, 0, 0}},
		{{0, 1, 1}, {0, 1, 0}, {0, 1, 0}},
		{{0, 0, 0}, {1, 1, 1}, {0, 0, 1}},
		{{0, 1, 0}, {0, 1, 0}, {1, 1, 0}},
	},
	// J
	{
		{{0, 0, 1}, {1, 1, 1}, {0, 0, 0}},
		{{0, 1, 0}, {0, 1, 0}, {0, 1, 1}},
		{{0, 0, 0}, {1, 1, 1}, {1, 0, 0}},
		{{1, 1, 0}, {0, 1, 0}, {0, 1, 0}},
	},
	// S
	{
		{{0, 1, 1}, {1, 1, 0}, {0, 0, 0}},
		{{0, 1, 0}, {0, 1, 1}, {0, 0, 1}},
		{{0, 0, 0}, {0, 1, 1}, {1, 1, 0}},
		{{1, 0, 0}, {1, 1, 0}, {0, 1, 0}},
	},
	// Z
	{
		{{1, 1, 0}, {0, 1, 1}, {0, 0, 0}},
		{{0, 0, 1}, {0, 1, 1}, {0, 1, 0}},
		{{0, 0, 0}, {1, 1, 0}, {0, 1, 1}},
		{{0, 1, 0}, {1, 1, 0}, {1, 0, 0}},
	},
}

func initTetrisGame(this js.Value, args []js.Value) interface{} {
	tetrisGame = &TetrisGame{
		board:       make([][]int, 20),
		currentX:    4,
		currentY:    0,
		currentType: 0,
		rotation:    0,
		score:       0,
		gameOver:    false,
	}

	for i := 0; i < 20; i++ {
		tetrisGame.board[i] = make([]int, 10)
	}

	return "OK"
}

func updateTetrisGame(this js.Value, args []js.Value) interface{} {
	if tetrisGame == nil {
		return map[string]interface{}{
			"gameOver": true,
			"score":    0,
		}
	}
	if tetrisGame.gameOver {
		return map[string]interface{}{
			"gameOver": true,
			"score":    tetrisGame.score,
		}
	}

	// ブロックを下に移動
	if canMoveTetris(0, 1, tetrisGame.rotation) {
		tetrisGame.currentY++
	} else {
		// ブロックを固定
		fixTetrisBlock()
		// ライン消去チェック
		clearLines()
		// 新しいブロック生成
		tetrisGame.currentX = 4
		tetrisGame.currentY = 0
		tetrisGame.currentType = (tetrisGame.currentType + 1) % len(tetrominos)
		tetrisGame.rotation = 0

		// ゲームオーバーチェック
		if !canMoveTetris(0, 0, 0) {
			tetrisGame.gameOver = true
		}
	}

	// 配列をフラット化
	boardFlat := make([]interface{}, 0)
	for i := 0; i < 20; i++ {
		row := make([]interface{}, 10)
		for j := 0; j < 10; j++ {
			row[j] = tetrisGame.board[i][j]
		}
		boardFlat = append(boardFlat, row)
	}

	return map[string]interface{}{
		"board":       boardFlat,
		"currentX":    tetrisGame.currentX,
		"currentY":    tetrisGame.currentY,
		"currentType": tetrisGame.currentType,
		"rotation":    tetrisGame.rotation,
		"score":       tetrisGame.score,
		"gameOver":    tetrisGame.gameOver,
	}
}

func moveTetris(this js.Value, args []js.Value) interface{} {
	if tetrisGame == nil {
		return "ゲームが初期化されていません"
	}
	if tetrisGame.gameOver {
		return "ゲームオーバー"
	}
	if len(args) < 1 {
		return "引数が不足しています"
	}

	direction := args[0].String()
	switch direction {
	case "left":
		if canMoveTetris(-1, 0, tetrisGame.rotation) {
			tetrisGame.currentX--
		}
	case "right":
		if canMoveTetris(1, 0, tetrisGame.rotation) {
			tetrisGame.currentX++
		}
	case "down":
		if canMoveTetris(0, 1, tetrisGame.rotation) {
			tetrisGame.currentY++
		}
	case "rotate":
		newRotation := (tetrisGame.rotation + 1) % 4
		if canMoveTetris(0, 0, newRotation) {
			tetrisGame.rotation = newRotation
		}
	}

	return "OK"
}

func canMoveTetris(dx, dy, rotation int) bool {
	shape := tetrominos[tetrisGame.currentType][rotation]
	newX := tetrisGame.currentX + dx
	newY := tetrisGame.currentY + dy

	for i := 0; i < len(shape); i++ {
		for j := 0; j < len(shape[i]); j++ {
			if shape[i][j] == 1 {
				x := newX + j
				y := newY + i
				if x < 0 || x >= 10 || y >= 20 {
					return false
				}
				if y >= 0 && tetrisGame.board[y][x] != 0 {
					return false
				}
			}
		}
	}
	return true
}

func fixTetrisBlock() {
	shape := tetrominos[tetrisGame.currentType][tetrisGame.rotation]
	for i := 0; i < len(shape); i++ {
		for j := 0; j < len(shape[i]); j++ {
			if shape[i][j] == 1 {
				x := tetrisGame.currentX + j
				y := tetrisGame.currentY + i
				if y >= 0 && y < 20 && x >= 0 && x < 10 {
					tetrisGame.board[y][x] = tetrisGame.currentType + 1
				}
			}
		}
	}
}

func clearLines() {
	linesCleared := 0
	for i := 19; i >= 0; i-- {
		full := true
		for j := 0; j < 10; j++ {
			if tetrisGame.board[i][j] == 0 {
				full = false
				break
			}
		}
		if full {
			// ラインを削除
			for k := i; k > 0; k-- {
				tetrisGame.board[k] = tetrisGame.board[k-1]
			}
			tetrisGame.board[0] = make([]int, 10)
			linesCleared++
			i++ // 同じ行を再チェック
		}
	}
	tetrisGame.score += linesCleared * 100
}

// ユーティリティ関数
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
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

	// ゲーム関数を登録
	js.Global().Set("goInitInvaderGame", js.FuncOf(initInvaderGame))
	js.Global().Set("goUpdateInvaderGame", js.FuncOf(updateInvaderGame))
	js.Global().Set("goMoveInvaderPlayer", js.FuncOf(moveInvaderPlayer))
	js.Global().Set("goShootInvaderBullet", js.FuncOf(shootInvaderBullet))

	js.Global().Set("goInitBreakoutGame", js.FuncOf(initBreakoutGame))
	js.Global().Set("goUpdateBreakoutGame", js.FuncOf(updateBreakoutGame))
	js.Global().Set("goMoveBreakoutPaddle", js.FuncOf(moveBreakoutPaddle))

	js.Global().Set("goInitTetrisGame", js.FuncOf(initTetrisGame))
	js.Global().Set("goUpdateTetrisGame", js.FuncOf(updateTetrisGame))
	js.Global().Set("goMoveTetris", js.FuncOf(moveTetris))

	fmt.Println("Go WebAssembly初期化完了！")

	// プログラムを終了させない
	<-make(chan bool)
}
