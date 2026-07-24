# Mojibake (文字化け)

Shift_JIS / CP932 エンコーディングのレガシーCSVファイルを、UTF-8 (BOM付き) へ変換・正規化するGo言語製CLIツール。

A high performance Go CLI utility designed to ingest legacy Japanese CSV files, normalize full-width alphanumerics to half-width, and output Excel-friendly UTF-8 CSVs with BOM headers.

## 機能 (Features)

* **自動エンコーディング検出:** Shift_JIS, EUC-JP, UTF-8 の入力ファイルを自動判別
* **Excel文字化け対策:** UTF-8 BOM (`0xEF, 0xBB, 0xBF`) の自動付与
* **全角英数正規化:** 全角英数字 (`１２３`, `ＡＢＣ`) を半角 (`123`, `ABC`) に自動変換
* **カタカナ正規化オプション:** `-kana` フラグにより半角カタカナを全角カタカナに変換

## 使い方 (Usage)

### ビルド (Build)

```bash
go build -o mojibake main.go

```

### 実行 (Run)

```bash
./mojibake -i input.csv -o output.csv [-kana]

```