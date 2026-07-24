package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/saintfish/chardet"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
	"golang.org/x/text/width"
)

// utf8BOM は、Excel等での文字化け（Mojibake）を防ぐためのUTF-8 BOMヘッダ
var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

type Converter struct {
	inPath   string
	outPath  string
	normKana bool
}

func main() {
	var (
		in   = flag.String("i", "", "入力ファイルパス")
		out  = flag.String("o", "", "出力ファイルパス (UTF-8)")
		kana = flag.Bool("kana", false, "半角カタカナを全角カタカナに変換する")
	)
	flag.Parse()

	// フラグ未指定時は位置引数から取得
	if *in == "" || *out == "" {
		if flag.NArg() < 2 {
			fmt.Fprintf(os.Stderr, "Usage: mojibake -i <input.csv> -o <output.csv> [-kana]\n")
			os.Exit(1)
		}
		*in = flag.Arg(0)
		*out = flag.Arg(1)
	}

	c := &Converter{
		inPath:   *in,
		outPath:  *out,
		normKana: *kana,
	}

	if err := c.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

// Run はCSVの文字コード自動判別、変換および正規化処理を実行する
func (c *Converter) Run() error {
	rawBytes, err := os.ReadFile(c.inPath)
	if err != nil {
		return fmt.Errorf("read input file: %w", err)
	}

	w, err := os.Create(c.outPath)
	if err != nil {
		return fmt.Errorf("create output: %w", err)
	}
	defer w.Close()

	// Excelでの自動判別用にBOMを出力
	if _, err := w.Write(utf8BOM); err != nil {
		return fmt.Errorf("write BOM: %w", err)
	}

	// 文字コードの自動検出
	enc, err := detectEncoding(rawBytes)
	if err != nil {
		return fmt.Errorf("detect encoding: %w", err)
	}

	// デコードストリームを作成
	tr := transform.NewReader(bytesReader(rawBytes), enc.NewDecoder())

	cr := csv.NewReader(tr)
	cw := csv.NewWriter(w)

	for {
		row, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("read record: %w", err)
		}

		cleanRow := make([]string, len(row))
		for i, v := range row {
			cleanRow[i] = sanitize(v, c.normKana)
		}

		if err := cw.Write(cleanRow); err != nil {
			return fmt.Errorf("write record: %w", err)
		}
	}

	cw.Flush()
	return cw.Error()
}

// detectEncoding はバイト配列から文字コードを自動検出して対応する encoding.Encoding を返す
func detectEncoding(b []byte) (encoding.Encoding, error) {
	detector := chardet.NewTextDetector()
	result, err := detector.DetectBest(b)
	if err != nil {
		// 検出に失敗した場合は安全のため Shift_JIS (CP932) にフォールバック
		return japanese.ShiftJIS, nil
	}

	switch strings.ToUpper(result.Charset) {
	case "UTF-8", "UTF8":
		return unicode.UTF8, nil
	case "EUC-JP":
		return japanese.EUCJP, nil
	case "SHIFT_JIS", "CP932":
		return japanese.ShiftJIS, nil
	default:
		// 未知またはレガシーな文字コード判定の場合は Shift_JIS をデフォルトフォールバックとする
		return japanese.ShiftJIS, nil
	}
}

// bytesReader は []byte から io.Reader を生成するヘルパー
func bytesReader(b []byte) io.Reader {
	return strings.NewReader(string(b))
}

// sanitize は全角英数を半角に正規化し、必要に応じて半角カナを全角に変換する
func sanitize(s string, normKana bool) string {
	if normKana {
		return strings.TrimSpace(norm.NFC.String(width.Fold.String(s)))
	}
	return strings.TrimSpace(width.Narrow.String(s))
}