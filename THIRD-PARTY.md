# クレジットとライセンス

## WioGotchi(元のゲーム)

ゲーム制作: avocadoneko — https://github.com/avocadoneko/WioGotchi

このリポジトリのゲームの中身(ルール、画面、絵のデータ、文章)は WioGotchi を Go に
書き写したものです。**元リポジトリには LICENSE ファイルがありません。** 公開・配布の前に
作者の許可を得てください。

## Go Gopher

The Go gopher was designed by Renée French.
Original: https://go.dev/blog/gopher
License: Creative Commons Attribution 4.0 International (CC BY 4.0)
https://creativecommons.org/licenses/by/4.0/

WioGotchi では原作をもとにドット絵化し、色・衣装・姿の変更とアニメーションを加えています
(gopher/sprites_data.go はそのデータの変換)。原作者や Go プロジェクトによる公式作品・推奨作品ではありません。

## フォント

M PLUS Rounded 1c Medium から、必要な文字をビットマップ化したもの(gopher/font_data.go)。
Copyright 2016 The Rounded M+ Project Authors.
License: SIL Open Font License 1.1 — 全文は FONT-LICENSE.txt

## DOT ILLUST

アイコンの一部は DOT ILLUST(nko)の素材です。利用規約(https://dot-illust.net/terms/)により
再配布できないため、このリポジトリには含めていません。各自でダウンロードして変換します
(PORTING.md の「DOT ILLUST のアイコン」)。

## ソフトウェア

- TinyGo — BSD 3-Clause
  (tools/stackcheck/stacksize は TinyGo v0.44.0 の stacksize パッケージの写しです)
- tinygo.org/x/drivers(ili9341, flash, sdcard)— BSD 3-Clause
- tinygo.org/x/tinyfs(FatFs を含む)— BSD 3-Clause / FatFs ライセンス
- 描画アルゴリズム(円・角丸・三角形の塗りつぶし、スプライトの切り取りと色変換)は
  Seeed_Arduino_LCD(TFT_eSPI、Adafruit_GFX 由来)と同じ手順で書いています。
  harness/cpp/fake/TFT_eSPI.h はその関数本体の写しです。
  TFT_eSPI(Adafruit_ILI9341 由来): MIT License / Adafruit_GFX の関数: BSD License
  (Seeed_Arduino_LCD の license.txt)
- internal/preview, web/, tools/capture.cjs は BeautifulTinyGo の wasm-preview テンプレートから —
  MIT License, Copyright (c) 2026 satoken and BeautifulTinyGo contributors
