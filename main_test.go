package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/text/encoding/japanese"
)

func TestSanitize(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		normKana bool
		expected string
	}{
		{
			name:     "full-width numbers to half-width",
			input:    "０９０-１２３４-５６７８",
			normKana: false,
			expected: "090-1234-5678",
		},
		{
			name:     "full-width alphabet to half-width",
			input:    "ＡＢＣ-１２３",
			normKana: false,
			expected: "ABC-123",
		},
		{
			name:     "preserve kanji and kana",
			input:    "東京都千代田区丸の内１-１-１",
			normKana: false,
			expected: "東京都千代田区丸の内1-1-1",
		},
		{
			name:     "preserve full-width spaces",
			input:    "山田 太郎",
			normKana: false,
			expected: "山田 太郎",
		},
		{
			name:     "half-width katakana preserved when normKana is false",
			input:    "ﾃｽﾄ",
			normKana: false,
			expected: "ﾃｽﾄ",
		},
		{
			name:     "half-width katakana folded when normKana is true",
			input:    "ﾃｽﾄ",
			normKana: true,
			expected: "テスト",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sanitize(tt.input, tt.normKana)
			if got != tt.expected {
				t.Errorf("sanitize(%q, %v) = %q; want %q", tt.input, tt.normKana, got, tt.expected)
			}
		})
	}
}

func TestConverter_Run(t *testing.T) {
	tmpDir := t.TempDir()

	inPath := filepath.Join(tmpDir, "input_sjis.csv")
	outPath := filepath.Join(tmpDir, "output_utf8.csv")

	// テスト用 Shift_JIS データの作成 (動的にエンコード)
	rawUTF8 := "ID,氏名,フリガナ\n０００１,山田 太郎,ﾔﾏﾀﾞ\n"
	encoder := japanese.ShiftJIS.NewEncoder()
	sjisBytes, err := encoder.Bytes([]byte(rawUTF8))
	if err != nil {
		t.Fatalf("failed to encode shift-jis test data: %v", err)
	}

	if err := os.WriteFile(inPath, sjisBytes, 0644); err != nil {
		t.Fatalf("failed to create temp input file: %v", err)
	}

	c := &Converter{
		inPath:   inPath,
		outPath:  outPath,
		normKana: true,
	}

	if err := c.Run(); err != nil {
		t.Fatalf("Converter.Run() returned error: %v", err)
	}

	result, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}

	// UTF-8 BOM ヘッダー (0xEF, 0xBB, 0xBF) の検証
	bom := []byte{0xEF, 0xBB, 0xBF}
	if !bytes.HasPrefix(result, bom) {
		t.Errorf("expected UTF-8 BOM prefix, got %v", result[:3])
	}

	// 改行コードを吸収して検証
	content := string(bytes.TrimPrefix(result, bom))
	content = strings.ReplaceAll(content, "\r\n", "\n")

	want := "0001,山田 太郎,ヤマダ"
	if !strings.Contains(content, want) {
		t.Errorf("expected content to contain %q, got:\n%s", want, content)
	}
}