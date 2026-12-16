# 移植メモ(Arduino版 → TinyGo版)

元: [avocadoneko/WioGotchi](https://github.com/avocadoneko/WioGotchi) `574afc5`(2026-12-07)の `Gopher/`。
道具: TinyGo 0.43.0 / Go 1.26.0 / tinygo.org/x/drivers 0.36.0 / tinygo.org/x/tinyfs 0.5.0。
進め方は [BeautifulTinyGo](https://github.com/sat0ken/BeautifulTinyGo) の tinygo-port / tinygo-best-practices に沿っています。

## 対応表

| 元(C++) | Go |
|---|---|
| Model.h, Souvenirs.h, Sensors.h, Input.h, ClockEditor.h | gopher/model.go, souvenirs.go, sensors.go, input.go, clock.go |
| Activities.h, LetterCatch.h, FlyMotion.h | gopher/activities.go |
| Ui.h, NameEditor.h, Credits.h, Development.h | gopher/ui.go, editors.go, review_on.go / review_off.go |
| RoomMotion.h, RaisedHands.h, Admin.h | gopher/room.go |
| Social.h | gopher/social.go(無線は NullRadio) |
| Drawing.h, Art.h, Sky.h | gopher/drawing.go, canvas.go |
| RoomArt.h, SeasonalRoom.h, SouvenirArt.h, SouvenirSprites.h | gopher/roomart.go, seasonal.go, souvenirart.go |
| BalanceArt.h, CatchArt.h, AdminArt.h | gopher/balanceart.go, catchart.go, adminart.go |
| Render.h | gopher/render.go |
| Journal.h, FileSlots.h, SdBackup.h | gopher/journal.go, fileslots.go |
| Gopher.ino, Audio.h | gopher/app.go, diag.go(Platform インターフェース越し) |
| Hardware.h, MotionBus.h, Accelerometer.h, Backlight.h | internal/wio/(`wioterminal` タグ) |
| *.generated.h, Font.h | tools/gendata で gopher/*_data.go に変換 |

ゲームの中身は関数ごとにそのまま写しています。描画は元と同じ 320×240 の8ビット(RGB332)
フレームバッファに、TFT_eSPI と同じアルゴリズム(円・角丸・三角形の塗り方、はみ出しの切り方、
16→8ビットの色変換)で描いてから転送します。

## 確かめたこと

- **元のファームウェアとの完全一致**(harness/README.md): 元の `Gopher.ino` をPCでビルドし、
  同じ入力(ボタン、加速度、明るさ、マイク、時刻、シリアルコマンド、SDの抜き差し)で
  両方を動かして、全フレームの画素、効果音、バックライト、シリアル出力、
  フラッシュとSDに書かれたセーブを比べました。
  - ランダムなプレイ 200 シナリオ(合計150万フレーム以上。ミニゲーム、たいじ、
    進化・死亡、日付をまたぐ時間経過、管理画面を含む)
  - 旧形式セーブ: スキーマ 2(2種)・3・4(2種)・5・6・7 を、フラッシュから/SDから、
    時計あり/時計なしで起動する 48 シナリオ
  - すべて1バイトも違いませんでした。保存されるバイト列も同じなので、
    **Arduino版のセーブはそのまま読め、TinyGo版のセーブもArduino版で読めます**。
- `go test ./...`: ジャーナルの書き込み・世代交代・書き込み途中の電源断からの復旧、
  スキーマ5の読み込み、全画面×各ミニゲームで `Render` がヒープ確保0回であること。
- `tinygo build -target=wioterminal -print-allocs=wiogotchi/gopher`: 起動時の1か所を除き、
  ループ中のヒープ確保はありません(描画のクロージャや画面ラッパーは、パッケージ変数や
  メソッドに置き換えました)。
- サイズ: flash 368 KB / RAM 125 KB(うちフレームバッファ 76.8 KB)。

**実機ではまだ動かしていません。** 下の「実機で確かめること」を見てください。

## 元と違うところ

1. **おでかけ(Bluetooth)は第一段階では使えません。** TinyGo には Wio Terminal の
   RTL8720DN 用 BLE ドライバがありません。メニューと設定の「つうしん」は
   「まだ つかえないよ」と表示します(体調が悪いときなどは元と同じ断り文句が先に出ます)。
   訪問のルールと通信データの形式(45バイト)は gopher/social.go に残してあり、
   `RadioSupported` を true にして `Radio` を実装すれば有効になります。
2. **時計**: TinyGo のランタイムは起動時に SAMD51 の RTC をリセットして自分のタイマーに使います。
   そこで時刻は「起動からの経過時間+基準時刻」で持ち、1秒ごとにバックアップRAM(BKUPRAM)へ
   書いています。リセットでは消えないので、元と同じくリセット後も時計の入力なしで続きから
   遊べます(約1秒の誤差)。電源が切れたときは、元と同じく時計の画面になります。
3. **ブザー**: 元は `tone()`(TC0 割り込みでピンを反転)、こちらは TCC0 の PWM(デューティ50%)。
   音の高さ・長さ・並びは同じです。バックライトは元と同じく TC1 割り込みのソフトPWM
   (約1.2kHz)で、TCC0 をブザーに譲っています。
4. **LCD**: TFT_eSPI の代わりに drivers/ili9341(SPI3 40MHz、Rotation270 = 元の setRotation(3))。
   8→16ビットの色の戻し方は `pushSprite` と同じです。
5. **QSPIフラッシュ**: SFUD の代わりに drivers/flash。元と同じく 4KiB セクター単位で、
   書き込み先のアドレスそのものを消去します。保存場所(末尾 256KiB、レビュー版はその手前)も同じ。
6. **SDカード**: Seeed_Arduino_FS の代わりに drivers/sdcard + tinyfs/fatfs。
   フォルダ構成(`/WIOGOTCH/<ID上位>/<ID下位>/N0.SAV`…)は同じです。tinyfs が
   「新規作成のみ」を持たないため、存在確認してから作っています。
7. **レビュー版**: 元の `QuickLifecycle=true` は `-tags review`(`make review`)。
   シリアルの `0-9 / J / C / N / X / W / R` もレビュー版でだけ効くのは元と同じです。
   `S / P / G / M` は通常版でも使え、出力は元と同じ形式です。
8. **浮動小数**: 比較はPC上の C++ を `-ffp-contract=off` でビルドして行いました。
   実機の Arduino 版(GCC)が積和をFMAにまとめている箇所があれば、最下位ビットの丸めが
   違って、まれに1ピクセルずれたり判定が変わる可能性はあります。ゲームとしての差はありません。
9. **DOT ILLUST のアイコン**: 利用規約で再配布できないため、このリポジトリには入っていません。
   元の `tools/make_icons.py` で `DotIcons.generated.h` を作ってから `make data` すると
   `gopher/doticons_generated.go` ができ、`-tags doticons` で組み込まれます。
   なしでビルドすると、ごはん・おやつ・なでる等のアイコンが空白になります
   (そうじ・たいじ・パソコン・クレジットのアイコンはプログラムで描いているので出ます)。

## 実機で確かめること

ハーネスはゲームの中身を保証しますが、次はPCでは確かめられません。

- 画面の向きと色(RGB/BGR、反転)、フレームの転送速度(元は80msごとに描画)
- 5方向キーとA/B/Cの割り当て(C=もどる、B=きめる、A=メニュー)
- 加速度センサー(ビットバンギングI2C)の初期化と、かたむけ・ゆらしの感度
- 光センサーとマイクの値の範囲(12ビット)
- ブザーの音、バックライトの明るさ4段階
- Arduino版で遊んでいた本体にTinyGo版を書き込んだとき、セーブが読めること
  (`S` コマンドの `restoredFromSave` が true)
- SDカードの抜き差しとバックアップ(`sdBackupOk`)
- リセットボタンのあと時計が続きから動くこと

## M5Stack(Basic / Gray)

`internal/m5stack`(`m5stack` タグ)と `cmd/m5stack` が M5Stack 用の `gopher.Platform` です。
ゲームの中身(gopher/)は Wio Terminal 版と同じものを使い、何も変えていません。

| | Wio Terminal | M5Stack Basic / Gray |
|---|---|---|
| 画面 | ILI9341, SPI3 40MHz, Rotation270 | ILI9342C, SPI2 40MHz, 回転なし(MADCTL BGR のみ)。後期のIPS版は M5GFX と同じ判定(LCDリセット線のプルアップ)で色反転 |
| キー | 5方向キー + A/B/C | A/B/C の3つを8キーに割り当て(`internal/m5stack/keys.go`、README の表) |
| セーブ | QSPIフラッシュ 末尾256KiB | ESP32 の SPI フラッシュ、同じアドレス(0x3C0000〜、レビュー版はその手前)・同じ形式。マスクROMの関数を、ESP-IDF と同じくキャッシュを止めて IRAM から呼ぶ |
| SDカード | SPI2、挿抜検出あり | LCD と SPI2 を共有、挿抜検出なし(マウント失敗=カードなし)。カードを使う前に 4MHz、描画の前に 40MHz に設定し直す |
| 音 | ブザー(TCC0 PWM) | スピーカー GPIO25(LEDC PWM0)。大きすぎるのでデューティ 1/24 |
| バックライト | TC1 ソフトPWM | GPIO32(LEDC PWM1, 5kHz) |
| 時計 | BKUPRAM に毎秒保存 | RTC スローメモリに毎秒保存。ソフトリセットでは続きから。電源ボタンでのリセットは電源断と同じ扱いになることがあり、そのときは時計の画面 |
| 加速度 | LIS3DH | Gray: MPU6886 / MPU9250(I2C 0x68)。Basic: なし |
| 光・マイク | あり | なし。光は0、マイクは「B を押している間だけ大きな音」 |
| 本体ID | SAMD51 シリアル番号 | eFuse の MAC アドレス(SDのフォルダ名に使う) |

- **セーブの互換性**: フラッシュとSDに書くバイト列は Wio Terminal 版と同じです。
  SDのバックアップは本体IDごとのフォルダ(`/WIOGOTCH/<ID上位>/<ID下位>/`)なので、
  Wio Terminal の子を M5Stack に連れてくるには、PCでフォルダの中身を M5Stack のフォルダへ
  コピーします(M5Stack のフォルダ名は一度起動してSDに作られたものを見てください)。
- **TinyGo 0.44 の esp32 ターゲット**は Wi-Fi ドライバ用に `malloc` を `--wrap` するので、
  fatfs のC部分がリンクできません。`internal/m5stack/malloc.go` で素通しの `__wrap_*` を定義しています。
- **stackcheck** は Xtensa にも対応させました(`tools/stackcheck/stacksize/xtensa.go`)。
  ELF に再配置情報がないため、`entry` 命令からフレームサイズを、CALL0/4/8/12 と L32R の
  リテラルから呼び出し先を読みます。ESP32 では割り込みが実行中のスタックの上で動くので、
  割り込みハンドラの最深経路 + 例外フレーム96バイト(またはROMのフラッシュ関数用の512バイト)を足します。
  2026-12-16 時点: 9,936 / 16,384 バイト。

### M5Stack の実機で確かめること

- 画面の色(特に後期の Basic で反転が正しいか)と向き
- ボタンの割り当てが使いやすいか(長押しの0.6秒、B+A/B+C)
- スピーカーの音量
- セーブ: `S` コマンドで `restoredFromSave`、電源を入れ直して続きから遊べるか
- SDカードのバックアップ(`sdBackupOk`)と、描画が遅くならないか
- Gray: バランスゲームで、右を下げると右に傾くか(逆なら `internal/m5stack/imu.go` の `imuSignX` を -1 に)

## ビルドに必要なもの

- TinyGo 0.43.0(Go 1.25〜1.27)
- 元リポジトリのチェックアウト(`make data` と `make compare` のときだけ)
- `make compare` には C++17 コンパイラと Python 3、`make capture` には Node.js
