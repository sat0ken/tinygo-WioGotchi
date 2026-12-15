# WioGotchi for TinyGo

[WioGotchi](https://github.com/avocadoneko/WioGotchi)(Wio Terminal で Gopher くんを育てるゲーム)を
TinyGo に移植したものです。元の Arduino 版と画面・動き・セーブデータが同じになるように、
関数ごとに書き写し、元のファームウェアと全フレームを突き合わせて確かめています。

- Arduino 版のセーブ(本体のフラッシュ、SDカードのバックアップ)をそのまま読めます。
- 第一段階では Bluetooth の「おでかけ」は使えません(TinyGo に Wio Terminal 用 BLE がないため)。
- 違いと確かめたことの詳細: [PORTING.md](PORTING.md)

## ビルドと書き込み

TinyGo 0.43.0 が必要です。

```sh
make firmware                  # build/wiogotchi.uf2
make flash                     # USB でつないだ Wio Terminal に書き込む
make review                    # 1分で育つレビュー版(元の QuickLifecycle)
```

DOT ILLUST のアイコンは再配布できないので入っていません。入れる場合は元リポジトリの
`tools/make_icons.py` でデータを作り、`make data ORIGINAL=../WioGotchi` のあと
`make firmware TAGS=doticons` でビルドします。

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
