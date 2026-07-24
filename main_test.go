package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/transform"
)

func TestSanitize(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "full-width numbers to half-width",
			input:    "０９０-１２３４-５６７８",
			expected: "090-1234-5678",
		},
		{
			name:     "full-width alphabet to half-width",
			input:    "ＡＢＣ-１２３",
			expected: "ABC-123",
		},
		{
			name:     "preserve kanji and kana",
			input:    "東京都千代田区丸の内１-１-１",
			expected: "東京都千代田区丸の内1-1-1",
		},
		{
			name:     "preserve full-width spaces",
			input:    "山田 太郎",
			expected: "山田 太郎",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sanitize(tt.input)
			if got != tt.expected {
				t.Errorf("sanitize(%q) = %q; want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestConverter_Run(t *testing.T) {
	tmpDir := t.TempDir()

	inPath := filepath.Join(tmpDir, "input_sjis.csv")
	outPath := filepath.Join(tmpDir, "output_utf8.csv")

	// Shift_JIS エンコード済みサンプルデータを作成
	rawShiftJIS := "ID,氏名,電話番号\n０００１,山田 太郎,０９０-１２３４-５６７８\n"

	var buf bytes.Buffer
	w := transform.NewWriter(&buf, japanese.ShiftJIS.NewEncoder())
	if _, err := w.Write([]byte(rawShiftJIS)); err != nil {
		t.Fatalf("failed to write shift-jis data: %v", err)
	}
	w.Close()

	if err := os.WriteFile(inPath, buf.Bytes(), 0644); err != nil {
		t.Fatalf("failed to create temp input file: %v", err)
	}

	c := &Converter{
		inPath:  inPath,
		outPath: outPath,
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

	// 変換後テキストの検証
	content := string(result[3:])
	if !strings.Contains(content, "0001") {
		t.Errorf("expected normalized digit '0001', got content:\n%s", content)
	}
	if !strings.Contains(content, "090-1234-5678") {
		t.Errorf("expected normalized phone number '090-1234-5678', got content:\n%s", content)
	}
	if !strings.Contains(content, "山田 太郎") {
		t.Errorf("expected Japanese name preserved, got content:\n%s", content)
	}
}
