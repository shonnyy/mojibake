package main

import (
	"encoding/csv"
	"fmt"
	"os"

	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/transform"
)

func main() {
	outPath := "sample_shiftjis.csv"

	file, err := os.Create(outPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "サンプルファイルの作成に失敗しました: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	// Shift_JIS (CP932) エンコーダを作成
	enc := japanese.ShiftJIS.NewEncoder()
	w := csv.NewWriter(transform.NewWriter(file, enc))

	// テスト用データ (全角英数、和暦・西暦、日本語名などを混在)
	records := [][]string{
		{"ID", "氏名", "電話番号", "住所", "登録日"},
		{"０００１", "山田 太郎", "０９０-１２３４-５６７８", "東京都千代田区丸の内１-１-１", "２０２６/０７/２４"},
		{"０００２", "佐藤 花子", "０３-９８７６-５４３２", "大阪府大阪市北区梅田２-２-２", "２０２６/０１/１５"},
		{"０００３", "鈴木 一郎", "０８０-５５５５-９９９９", "福岡県福岡市中央区天神３-３-３", "２０２５/１２/０１"},
	}

	for _, rec := range records {
		if err := w.Write(rec); err != nil {
			fmt.Fprintf(os.Stderr, "行の書き込みに失敗しました: %v\n", err)
			os.Exit(1)
		}
	}

	w.Flush()
	if err := w.Error(); err != nil {
		fmt.Fprintf(os.Stderr, "ライターエラー: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Shift_JIS テストファイルを生成しました: %s\n", outPath)
}
