# 元のファームウェアとの突き合わせ

Arduino版 WioGotchi の `Gopher.ino` をそのままPC上でビルドし、Go版と同じ入力を与えて、
出力が1バイトも違わないことを確かめる仕組みです。

```
harness/
├── cpp/            元の Gopher.ino をPCで動かすための代用品
│   ├── fake/       Arduino.h, TFT_eSPI.h, Hardware.h, MotionBus.h, Bluetooth.h,
│   │               Backlight.h, Seeed_Arduino_FS.h の代用(後述)
│   ├── main.cpp    シナリオを読んで setup()/loop() を回し、トレースを出す
│   └── makesave.cpp 元の Model/Journal でスキーマ2〜7のセーブを作る
├── gosim/          Go版を同じシナリオで動かし、同じ形式のトレースを出す
├── scenarios/      手書きのシナリオ
├── fuzz.py         ランダムなプレイのシナリオを作る
├── saves.py        各形式のセーブ(フラッシュ/SD)から起動するシナリオを作る
├── compare.sh      両方を走らせてトレースとフラッシュ内容を比べる
└── run-all.sh      上をまとめて実行する
```

## 使い方

```sh
make compare ORIGINAL=/path/to/WioGotchi      # 元リポジトリのチェックアウト
# 1シナリオだけ:
harness/compare.sh harness/scenarios/basic.txt
# 違いが出たフレームを画像で見る(両方に同じ環境変数を渡す):
FRAME_AT=257360 FRAME_OUT=/tmp/c.ppm build/harness/original scenario.txt > /dev/null
FRAME_AT=257360 FRAME_OUT=/tmp/g.ppm build/harness/gosim scenario.txt > /dev/null
```

## 比べているもの

トレースには次が時刻つきで並びます。

- `F <ms> <hash>`: 画面転送ごとの 320×240 8ビットフレームバッファの FNV-1a ハッシュ
- `T` / `N`: ブザーの tone / noTone(音の高さと長さ)
- `B`: バックライトの明るさ
- シリアル出力(`S` 診断JSON、`G`、`M` など)そのもの
- 最後にQSPIフラッシュ4MiB全体とSDカード上の全ファイルのハッシュ

## 代用品の考え方

- `TFT_eSPI.h`: Seeed_Arduino_LCD の `TFT_eSprite`(8ビット)の `drawPixel` / `drawFastHLine` /
  `fillRect` / `readPixel` と、`TFT_eSPI` の `fillCircle` / `fillCircleHelper` /
  `fillRoundRect` / `fillTriangle` の本体をそのまま写しています。元リポジトリの
  `tests/canvas.h` は円や三角形を簡略化しているため使っていません。
- `Hardware.h`: フラッシュはメモリ上の4MiB(書き込みはNORと同じくビットANDのみ)、
  RTCはシナリオで与える時刻、マイクはシナリオで与える値です。
- `MotionBus.h`: LIS3DH のレジスタを真似て、シナリオで与えた加速度(生の16ビット値)を返します。
- `Bluetooth.h`: 誰も見つからない無線。Go側も `NullRadio` で、比較時だけ
  `GOSIM_RADIO=1` で「おでかけ」メニューを元と同じ動きにしています。
- `Seeed_Arduino_FS.h`: メモリ上のファイルとディレクトリ。`FileSlots` / `SdBackup` は元のまま動きます。
- DOT ILLUST のアイコンデータが手元にないときは、`stub_icons.py` が全アイコン空の
  `DotIcons.generated.h` を作ります(Go側の `doticons` タグなしビルドと同じ描画)。

C++ は `-ffp-contract=off` でビルドしています。実機の GCC は `-O2` でも Cortex-M4 の
FMA への縮約をすることがあり、その場合は浮動小数の最下位ビットが違いうる点は
PORTING.md に書いています。
