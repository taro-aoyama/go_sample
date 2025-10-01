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
