// WebAssembly読み込み処理
const go = new Go();

async function loadWasm() {
    const status = document.getElementById('status');

    try {
        status.textContent = 'WebAssembly読み込み中...';
        status.className = 'loading';

        const result = await WebAssembly.instantiateStreaming(
            fetch('main.wasm'),
            go.importObject
        );

        // Goプログラムを実行
        go.run(result.instance);

        status.textContent = '✅ WebAssembly読み込み完了！全ての機能が利用可能です';
        status.className = 'ready';

        console.log('Go WebAssembly loaded successfully!');
    } catch (err) {
        status.textContent = '❌ 読み込みエラー: ' + err.message;
        status.className = 'error';
        console.error('Failed to load WASM:', err);
    }
}

// ページ読み込み時にWASMを初期化
window.addEventListener('load', loadWasm);

// 各機能のテスト関数

// 1. 基本的な関数呼び出し
function testSayHello() {
    const output = document.getElementById('output1');
    const result = goSayHello();
    output.textContent = result;
    output.className = 'output success';
}

// 2. 引数付き関数
function testGreet() {
    const output = document.getElementById('output2');
    const name = document.getElementById('nameInput').value;

    if (!name) {
        output.textContent = '名前を入力してください';
        output.className = 'output error';
        return;
    }

    const result = goGreet(name);
    output.textContent = result;
    output.className = 'output success';
}

// 3. 数値計算
function testAdd() {
    const output = document.getElementById('output3');
    const num1 = parseInt(document.getElementById('num1').value);
    const num2 = parseInt(document.getElementById('num2').value);

    const result = goAdd(num1, num2);
    output.textContent = `結果: ${num1} + ${num2} = ${result}`;
    output.className = 'output success';
}

// 4. 配列処理
function testSumArray() {
    const output = document.getElementById('output4');
    const array = [1, 2, 3, 4, 5, 10, 20, 30];

    const result = goSumArray(array);
    output.textContent = `配列 [${array.join(', ')}] の合計: ${result}`;
    output.className = 'output success';
}

// 5. オブジェクト返却
function testCreatePerson() {
    const output = document.getElementById('output5');
    const name = document.getElementById('personName').value;
    const age = parseInt(document.getElementById('personAge').value);

    const person = goCreatePerson(name, age);
    output.innerHTML = `
        <strong>作成されたオブジェクト:</strong><br>
        名前: ${person.name}<br>
        年齢: ${person.age}<br>
        挨拶: ${person.greeting}
    `;
    output.className = 'output success';
}

// 6. DOM操作
function testUpdateDOM() {
    const output = document.getElementById('output6');
    const text = document.getElementById('domText').value;

    const result = goUpdateDOM('domTarget', text);
    output.textContent = result;
    output.className = 'output success';
}

// 7. 非同期処理（コールバック）
function testDelayedGreeting() {
    const output = document.getElementById('output7');

    output.textContent = '処理中... 2秒お待ちください';
    output.className = 'output';

    const callback = (message) => {
        output.textContent = message;
        output.className = 'output success';
    };

    goDelayedGreeting(callback);
}

// 8. Promise
async function testAsyncOperation() {
    const output = document.getElementById('output8');

    try {
        output.textContent = '非同期処理実行中...';
        output.className = 'output';

        const result = await goAsyncOperation();

        output.innerHTML = `
            <strong>非同期処理結果:</strong><br>
            成功: ${result.success}<br>
            メッセージ: ${result.message}<br>
            時刻: ${result.time}
        `;
        output.className = 'output success';
    } catch (err) {
        output.textContent = 'エラー: ' + err.message;
        output.className = 'output error';
    }
}

// 9. カウンター
function testIncrement() {
    const output = document.getElementById('output9');
    const result = goIncrementCounter();
    output.textContent = `現在のカウント: ${result}`;
    output.className = 'output success';
}

function testGetCounter() {
    const output = document.getElementById('output9');
    const result = goGetCounter();
    output.textContent = `現在のカウント: ${result}`;
    output.className = 'output success';
}

function testResetCounter() {
    const output = document.getElementById('output9');
    const result = goResetCounter();
    output.textContent = result + ' (現在: 0)';
    output.className = 'output success';
}

// 10. エラーハンドリング
function testDivide() {
    const output = document.getElementById('output10');
    const num1 = parseFloat(document.getElementById('divNum1').value);
    const num2 = parseFloat(document.getElementById('divNum2').value);

    const result = goDivideNumbers(num1, num2);

    if (result.error) {
        output.textContent = `エラー: ${result.error}`;
        output.className = 'output error';
    } else {
        output.textContent = `結果: ${num1} ÷ ${num2} = ${result.result}`;
        output.className = 'output success';
    }
}

// 11. イベントリスナー
function setupClickListener() {
    const output = document.getElementById('output11');
    const result = goSetupEventListener('clickTarget', 'click');
    output.textContent = result + ' (黄色いボックスをクリックしてみてください。コンソールにログが出力されます)';
    output.className = 'output success';
}

// 12. JSON処理
function testProcessJSON() {
    const output = document.getElementById('output12');
    const jsonData = {
        name: 'テストデータ',
        value: 42
    };

    const jsonString = JSON.stringify(jsonData);
    const result = goProcessJSON(jsonString);

    output.innerHTML = `
        <strong>入力JSON:</strong> ${jsonString}<br>
        <strong>処理結果:</strong><br>
        処理済み: ${result.processed}<br>
        名前: ${result.name}<br>
        2倍の値: ${result.doubled}<br>
        メッセージ: ${result.message}
    `;
    output.className = 'output success';
}

// 13. LocalStorage
function testSaveStorage() {
    const output = document.getElementById('output13');
    const key = document.getElementById('storageKey').value;
    const value = document.getElementById('storageValue').value;

    if (!key || !value) {
        output.textContent = 'キーと値を入力してください';
        output.className = 'output error';
        return;
    }

    const result = goSaveToLocalStorage(key, value);
    output.textContent = result;
    output.className = 'output success';
}

function testLoadStorage() {
    const output = document.getElementById('output13');
    const key = document.getElementById('storageKey').value;

    if (!key) {
        output.textContent = 'キーを入力してください';
        output.className = 'output error';
        return;
    }

    const result = goLoadFromLocalStorage(key);

    if (result.includes('見つかりません')) {
        output.textContent = result;
        output.className = 'output error';
    } else {
        output.textContent = `読み込んだ値: ${result}`;
        output.className = 'output success';
    }
}

// エラーハンドリング
window.addEventListener('error', (event) => {
    console.error('JavaScript Error:', event.error);
});

// デバッグ用
console.log('app.js loaded');

// ========================
// ゲーム実装
// ========================

// インベーダーゲーム
let invaderInterval = null;

function startInvaderGame() {
    if (invaderInterval) {
        clearInterval(invaderInterval);
    }

    const canvas = document.getElementById('invaderCanvas');
    const ctx = canvas.getContext('2d');

    goInitInvaderGame();

    invaderInterval = setInterval(() => {
        const state = goUpdateInvaderGame();
        renderInvaderGame(ctx, state);

        if (state.gameOver) {
            clearInterval(invaderInterval);
            ctx.fillStyle = '#fff';
            ctx.font = '30px Arial';
            ctx.fillText('GAME OVER', 120, 200);
            ctx.font = '20px Arial';
            ctx.fillText('Score: ' + state.score, 150, 230);
        }
    }, 50);

    // キーボード操作
    document.addEventListener('keydown', handleInvaderKeydown);
}

function handleInvaderKeydown(e) {
    if (!invaderInterval) return;

    switch(e.key) {
        case 'ArrowLeft':
            goMoveInvaderPlayer('left');
            break;
        case 'ArrowRight':
            goMoveInvaderPlayer('right');
            break;
        case ' ':
            e.preventDefault();
            goShootInvaderBullet();
            break;
    }
}

function renderInvaderGame(ctx, state) {
    // 背景をクリア
    ctx.fillStyle = '#000';
    ctx.fillRect(0, 0, 400, 400);

    // インベーダーを描画
    ctx.fillStyle = '#0f0';
    for (let i = 0; i < state.invaders.length; i++) {
        for (let j = 0; j < state.invaders[i].length; j++) {
            if (state.invaders[i][j]) {
                const x = j * 40 + 10;
                const y = i * 30 + 20;
                ctx.fillRect(x, y, 20, 20);
            }
        }
    }

    // プレイヤーを描画
    ctx.fillStyle = '#00f';
    ctx.fillRect(state.playerX - 10, 360, 20, 10);

    // 弾を描画
    ctx.fillStyle = '#fff';
    for (let bullet of state.bullets) {
        ctx.fillRect(bullet.x - 2, bullet.y - 5, 4, 10);
    }

    // スコア更新
    document.getElementById('invaderScore').textContent = state.score;
}

function moveInvaderLeft() {
    goMoveInvaderPlayer('left');
}

function moveInvaderRight() {
    goMoveInvaderPlayer('right');
}

function shootInvader() {
    goShootInvaderBullet();
}

// ブロック崩し
let breakoutInterval = null;

function startBreakoutGame() {
    if (breakoutInterval) {
        clearInterval(breakoutInterval);
    }

    const canvas = document.getElementById('breakoutCanvas');
    const ctx = canvas.getContext('2d');

    goInitBreakoutGame();

    breakoutInterval = setInterval(() => {
        const state = goUpdateBreakoutGame();
        renderBreakoutGame(ctx, state);

        if (state.gameOver) {
            clearInterval(breakoutInterval);
            ctx.fillStyle = '#fff';
            ctx.font = '30px Arial';
            ctx.fillText('GAME OVER', 120, 200);
            ctx.font = '20px Arial';
            ctx.fillText('Score: ' + state.score, 150, 230);
        } else if (state.gameClear) {
            clearInterval(breakoutInterval);
            ctx.fillStyle = '#fff';
            ctx.font = '30px Arial';
            ctx.fillText('CLEAR!', 150, 200);
            ctx.font = '20px Arial';
            ctx.fillText('Score: ' + state.score, 150, 230);
        }
    }, 30);

    // キーボード操作
    document.addEventListener('keydown', handleBreakoutKeydown);
}

function handleBreakoutKeydown(e) {
    if (!breakoutInterval) return;

    switch(e.key) {
        case 'ArrowLeft':
            goMoveBreakoutPaddle('left');
            break;
        case 'ArrowRight':
            goMoveBreakoutPaddle('right');
            break;
    }
}

function renderBreakoutGame(ctx, state) {
    // 背景をクリア
    ctx.fillStyle = '#000';
    ctx.fillRect(0, 0, 400, 400);

    // ブロックを描画
    const colors = ['#f00', '#ff0', '#0f0', '#0ff', '#00f'];
    for (let i = 0; i < state.blocks.length; i++) {
        ctx.fillStyle = colors[i];
        for (let j = 0; j < state.blocks[i].length; j++) {
            if (state.blocks[i][j]) {
                const x = j * 40 + 5;
                const y = i * 25 + 20;
                ctx.fillRect(x, y, 35, 20);
            }
        }
    }

    // パドルを描画
    ctx.fillStyle = '#fff';
    ctx.fillRect(state.paddleX - 25, 360, 50, 10);

    // ボールを描画
    ctx.beginPath();
    ctx.arc(state.ballX, state.ballY, 5, 0, Math.PI * 2);
    ctx.fillStyle = '#fff';
    ctx.fill();

    // スコア更新
    document.getElementById('breakoutScore').textContent = state.score;
}

function moveBreakoutLeft() {
    goMoveBreakoutPaddle('left');
}

function moveBreakoutRight() {
    goMoveBreakoutPaddle('right');
}

// テトリス
let tetrisInterval = null;

function startTetrisGame() {
    if (tetrisInterval) {
        clearInterval(tetrisInterval);
    }

    const canvas = document.getElementById('tetrisCanvas');
    const ctx = canvas.getContext('2d');

    goInitTetrisGame();

    tetrisInterval = setInterval(() => {
        const state = goUpdateTetrisGame();
        renderTetrisGame(ctx, state);

        if (state.gameOver) {
            clearInterval(tetrisInterval);
            ctx.fillStyle = '#fff';
            ctx.font = '30px Arial';
            ctx.fillText('GAME OVER', 120, 200);
            ctx.font = '20px Arial';
            ctx.fillText('Score: ' + state.score, 150, 230);
        }
    }, 500);

    // キーボード操作
    document.addEventListener('keydown', handleTetrisKeydown);
}

function handleTetrisKeydown(e) {
    if (!tetrisInterval) return;

    switch(e.key) {
        case 'ArrowLeft':
            goMoveTetris('left');
            break;
        case 'ArrowRight':
            goMoveTetris('right');
            break;
        case 'ArrowDown':
            goMoveTetris('down');
            break;
        case ' ':
        case 'ArrowUp':
            e.preventDefault();
            goMoveTetris('rotate');
            break;
    }
}

function renderTetrisGame(ctx, state) {
    // 背景をクリア
    ctx.fillStyle = '#000';
    ctx.fillRect(0, 0, 400, 400);

    const colors = ['#000', '#0ff', '#ff0', '#f0f', '#0f0', '#f00', '#00f', '#ffa500'];
    const blockSize = 20;

    // ボードを描画
    for (let i = 0; i < 20; i++) {
        for (let j = 0; j < 10; j++) {
            if (state.board[i][j] !== 0) {
                ctx.fillStyle = colors[state.board[i][j]];
                ctx.fillRect(j * blockSize, i * blockSize, blockSize - 1, blockSize - 1);
            }
        }
    }

    // 現在のブロックを描画（回転対応）
    ctx.fillStyle = colors[state.currentType + 1];
    const tetrominos = [
        // I
        [
            [[0, 0, 0, 0], [1, 1, 1, 1], [0, 0, 0, 0], [0, 0, 0, 0]],
            [[0, 0, 1, 0], [0, 0, 1, 0], [0, 0, 1, 0], [0, 0, 1, 0]],
            [[0, 0, 0, 0], [0, 0, 0, 0], [1, 1, 1, 1], [0, 0, 0, 0]],
            [[0, 1, 0, 0], [0, 1, 0, 0], [0, 1, 0, 0], [0, 1, 0, 0]]
        ],
        // O
        [
            [[1, 1], [1, 1]],
            [[1, 1], [1, 1]],
            [[1, 1], [1, 1]],
            [[1, 1], [1, 1]]
        ],
        // T
        [
            [[0, 1, 0], [1, 1, 1], [0, 0, 0]],
            [[0, 1, 0], [0, 1, 1], [0, 1, 0]],
            [[0, 0, 0], [1, 1, 1], [0, 1, 0]],
            [[0, 1, 0], [1, 1, 0], [0, 1, 0]]
        ],
        // L
        [
            [[1, 0, 0], [1, 1, 1], [0, 0, 0]],
            [[0, 1, 1], [0, 1, 0], [0, 1, 0]],
            [[0, 0, 0], [1, 1, 1], [0, 0, 1]],
            [[0, 1, 0], [0, 1, 0], [1, 1, 0]]
        ],
        // J
        [
            [[0, 0, 1], [1, 1, 1], [0, 0, 0]],
            [[0, 1, 0], [0, 1, 0], [0, 1, 1]],
            [[0, 0, 0], [1, 1, 1], [1, 0, 0]],
            [[1, 1, 0], [0, 1, 0], [0, 1, 0]]
        ],
        // S
        [
            [[0, 1, 1], [1, 1, 0], [0, 0, 0]],
            [[0, 1, 0], [0, 1, 1], [0, 0, 1]],
            [[0, 0, 0], [0, 1, 1], [1, 1, 0]],
            [[1, 0, 0], [1, 1, 0], [0, 1, 0]]
        ],
        // Z
        [
            [[1, 1, 0], [0, 1, 1], [0, 0, 0]],
            [[0, 0, 1], [0, 1, 1], [0, 1, 0]],
            [[0, 0, 0], [1, 1, 0], [0, 1, 1]],
            [[0, 1, 0], [1, 1, 0], [1, 0, 0]]
        ]
    ];

    const shape = tetrominos[state.currentType][state.rotation];
    for (let i = 0; i < shape.length; i++) {
        for (let j = 0; j < shape[i].length; j++) {
            if (shape[i][j] === 1) {
                const x = (state.currentX + j) * blockSize;
                const y = (state.currentY + i) * blockSize;
                if (y >= 0) {
                    ctx.fillRect(x, y, blockSize - 1, blockSize - 1);
                }
            }
        }
    }

    // グリッド線を描画
    ctx.strokeStyle = '#333';
    for (let i = 0; i <= 20; i++) {
        ctx.beginPath();
        ctx.moveTo(0, i * blockSize);
        ctx.lineTo(200, i * blockSize);
        ctx.stroke();
    }
    for (let j = 0; j <= 10; j++) {
        ctx.beginPath();
        ctx.moveTo(j * blockSize, 0);
        ctx.lineTo(j * blockSize, 400);
        ctx.stroke();
    }

    // スコア更新
    document.getElementById('tetrisScore').textContent = state.score;
}

function moveTetrisLeft() {
    goMoveTetris('left');
}

function moveTetrisRight() {
    goMoveTetris('right');
}

function moveTetrisDown() {
    goMoveTetris('down');
}

function rotateTetris() {
    goMoveTetris('rotate');
}
