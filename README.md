# WioGotchi for TinyGo

[WioGotchi](https://github.com/avocadoneko/WioGotchi)(Wio Terminal で Gopher くんを育てるゲーム)を
TinyGo に移植したものです。元の Arduino 版と画面・動き・セーブデータが同じになるように、
関数ごとに書き写し、元のファームウェアと全フレームを突き合わせて確かめています。

- Arduino 版のセーブ(本体のフラッシュ、SDカードのバックアップ)をそのまま読めます。
- 第一段階では Bluetooth の「おでかけ」は使えません(TinyGo に Wio Terminal 用 BLE がないため)。
- 違いと確かめたことの詳細: [PORTING.md](PORTING.md)

## ビルドと書き込み

TinyGo 0.43.0 以降が必要です(0.44.0 で実機確認済み)。

```sh
make firmware                  # build/wiogotchi.uf2
make flash                     # USB でつないだ Wio Terminal に書き込む
make review                    # 1分で育つレビュー版(元の QuickLifecycle)
make stackcheck                # スタックあふれの検査だけ行う
```

`make firmware` と `make flash` は、ビルドの前に必ず `make stackcheck` を実行します。
ファームウェアの ELF とLLVM IR から、メインの処理が使うスタックの最大量を計算します。
それが `-stack-size`(Makefile の `STACK_SIZE`、16KB)を超えるときや、上限が求められない
ときは失敗し、書き込みまで進みません。関数値を通した呼び出しや再帰があると上限が
求められないので、`tools/stackcheck/indirect.txt` に呼び先や深さを書きます。

DOT ILLUST のアイコンは再配布できないので入っていません。入れる場合は元リポジトリの
`tools/make_icons.py` でデータを作り、`make data ORIGINAL=../WioGotchi` のあと
`make firmware TAGS=doticons` でビルドします。

## M5Stack(Basic / Gray)

```sh
make m5stack                   # build/wiogotchi-m5stack.bin
make flash-m5stack PORT=/dev/ttyUSB0   # USB でつないだ M5Stack に書き込む
```

ボタンは3つなので、次のように割り当てています。画面上部のラベル(左・まん中・右)が
A・B・C の長押し/押したときの動作です。

| 操作 | 意味 |
|---|---|
| A を押す / C を押す | ← / → |
| B を押す | きめる |
| B を押したまま A / C | ↑ / ↓(押し続けるとくり返し) |
| A を長押し(0.6秒) | もどる |
| C を長押し(0.6秒) | メニュー・へや |
| たいじ のとき B を長押し | マイクに息(M5Stack にはマイクがないため) |

セーブはWio Terminalと同じ形式・同じ位置(フラッシュ先頭4MiBの末尾256KiB)です。
光センサーとマイクはありません。Gray の加速度センサー(MPU6886/MPU9250)があれば
バランス・もじキャッチで遊べます。Basic では「センサーを たしかめてね」になります。
詳しくは [PORTING.md](PORTING.md) の「M5Stack」。

## ブラウザで遊ぶ

```sh
make serve                     # http://localhost:8080
```

`z` もどる / `x` きめる / `c` メニュー、矢印キー、`q` `e` でかたむけ、`w` でゆらす、`m` でマイクに息。

## 元のファームウェアとの突き合わせ

```sh
make compare ORIGINAL=../WioGotchi
```

元の `Gopher.ino` をPCでビルドしてGo版と同じ入力で動かし、画面・音・シリアル出力・
セーブを比べます。詳しくは [harness/README.md](harness/README.md)。

## ライセンス

[THIRD-PARTY.md](THIRD-PARTY.md) を見てください。元の WioGotchi には LICENSE ファイルが
ないため、公開・配布には作者の許可が必要です。
