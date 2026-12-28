package sub

import (
	"strings"
	"testing"
)

// The symbol for "hello" is the one the reference encoder draws: version 1,
// mask 0 and the same 21 rows.
func TestQRSymbol(t *testing.T) {
	want := []string{
		"111111100110001111111",
		"100000101100001000001",
		"101110100101101011101",
		"101110100011001011101",
		"101110101100101011101",
		"100000100000101000001",
		"111111101010101111111",
		"000000000011100000000",
		"101010100101000010010",
		"001011000010001000011",
		"010100101110100011111",
		"110010000000001000010",
		"011010110010101010000",
		"000000001111010100111",
		"111111100011011100111",
		"100000100011110110000",
		"101110101011011100011",
		"101110100100001100110",
		"101110101110100010101",
		"100000100100001010010",
		"111111101110101100011",
	}
	symbol, err := qrSymbol("hello")
	if err != nil {
		t.Fatal(err)
	}
	if symbol.version != 1 || symbol.mask != 0 || symbol.size != 21 {
		t.Fatalf("got version %d, mask %d, size %d; want 1, 0, 21", symbol.version, symbol.mask, symbol.size)
	}
	for y, row := range want {
		var got strings.Builder
		for x := 0; x < symbol.size; x++ {
			if symbol.modules[y][x] {
				got.WriteByte('1')
			} else {
				got.WriteByte('0')
			}
		}
		if got.String() != row {
			t.Errorf("row %d = %s, want %s", y, got.String(), row)
		}
	}
}

// The path covers the symbol inside a four-module quiet border.
func TestQRSVGPath(t *testing.T) {
	qr, err := qrSVGPath("https://sub.example.com/sub/page-test")
	if err != nil {
		t.Fatal(err)
	}
	if qr.ViewBox != 29+8 {
		t.Errorf("viewBox = %d, want 37", qr.ViewBox)
	}
	if !strings.HasPrefix(qr.Path, "M4 4h1v1h-1z") {
		t.Errorf("the path does not start at the top-left module inside the border: %.20s", qr.Path)
	}
	if strings.ContainsAny(qr.Path, `"<>&`) {
		t.Errorf("the path carries characters that would need escaping: %s", qr.Path)
	}
}
