package storage

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"
)

// decodedLP is a line pointer split back into its three fields.
type decodedLP struct {
	Offset int
	Flags  int
	Length int
}

// decodeLP reverses writeLinePointer's layout:
// offset bits 0-14 | flags bits 15-16 | length bits 17-31.
func decodeLP(raw uint32) decodedLP {
	return decodedLP{
		Offset: int(raw & 0x7FFF),
		Flags:  int((raw >> 15) & 0x3),
		Length: int((raw >> 17) & 0x7FFF),
	}
}

// readLP reads the line pointer stored for a slot (slot 0 sits right after the header).
func readLP(t *testing.T, p *Page, slot int) decodedLP {
	t.Helper()
	start := slot * LinePointerSize // index into p.Data, which already excludes the header
	return decodeLP(binary.LittleEndian.Uint32(p.Data[start : start+LinePointerSize]))
}

// tupleBytes returns the tuple bytes a line pointer points at.
func tupleBytes(p *Page, lp decodedLP) []byte {
	start := lp.Offset - HeaderSize
	return p.Data[start : start+lp.Length]
}

func TestWriteLinePointer_Encoding(t *testing.T) {
	tests := []struct {
		name   string
		offset int
		size   int
	}{
		{"example from comments", 8182, 10},
		{"single byte tuple", 8191, 1},
		{"zero length", 8192 - 100, 0},
		{"large tuple", HeaderSize + LinePointerSize, PageSize - HeaderSize - LinePointerSize},
		{"max 15-bit values", 0x7FFF, 0x7FFF}, // checks fields don't bleed into each other
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := GetNewPage()
			p.writeLinePointer(tc.offset, tc.size)

			raw := binary.LittleEndian.Uint32(p.Data[0:4])
			want := uint32(tc.offset) | uint32(LPNormal)<<15 | uint32(tc.size)<<17
			if raw != want {
				t.Fatalf("raw line pointer = %#08x (%032b), want %#08x (%032b)", raw, raw, want, want)
			}

			got := decodeLP(raw)
			if got.Offset != tc.offset {
				t.Errorf("offset = %d, want %d", got.Offset, tc.offset)
			}
			if got.Flags != LPNormal {
				t.Errorf("flags = %d, want %d (LP_NORMAL)", got.Flags, LPNormal)
			}
			if got.Length != tc.size {
				t.Errorf("length = %d, want %d", got.Length, tc.size)
			}
		})
	}
}

func TestWriteLinePointer_LittleEndianBytes(t *testing.T) {
	p := GetNewPage()
	p.writeLinePointer(8182, 10)

	// 8182 | 1<<15 | 10<<17 = 0x0014_9FF6 → little-endian F6 9F 14 00
	want := []byte{0xF6, 0x9F, 0x14, 0x00}
	if got := p.Data[0:4]; !bytes.Equal(got, want) {
		t.Fatalf("bytes = % X, want % X", got, want)
	}
}

func TestWriteLinePointer_WritesAtLower(t *testing.T) {
	p := GetNewPage()
	p.Header.Lower = HeaderSize + 2*LinePointerSize // pretend two slots are used

	p.writeLinePointer(8000, 42)

	// Slots 0 and 1 must be untouched.
	if !bytes.Equal(p.Data[0:8], make([]byte, 8)) {
		t.Errorf("earlier slots were modified: % X", p.Data[0:8])
	}
	if got := readLP(t, p, 2); got != (decodedLP{8000, LPNormal, 42}) {
		t.Errorf("slot 2 = %+v, want {8000 %d 42}", got, LPNormal)
	}
	// Must not write past its 4 bytes.
	if p.Data[12] != 0 {
		t.Errorf("wrote past the line pointer: Data[12] = %#x", p.Data[12])
	}
}

func TestWriteLinePointer_DoesNotMoveHeader(t *testing.T) {
	p := GetNewPage()
	before := p.Header
	p.writeLinePointer(8182, 10)
	if p.Header != before {
		t.Errorf("header changed: got %+v, want %+v", p.Header, before)
	}
}

func TestAddTuple_FirstTuple(t *testing.T) {
	p := GetNewPage()
	data := []byte("hello page") // 10 bytes

	slot, err := p.AddTuple(data)
	if err != nil {
		t.Fatalf("AddTuple: unexpected error: %v", err)
	}
	if slot != 0 {
		t.Errorf("slot = %d, want 0", slot)
	}
	if want := uint16(PageSize - len(data)); p.Header.Upper != want {
		t.Errorf("Upper = %d, want %d", p.Header.Upper, want)
	}
	if want := uint16(HeaderSize + LinePointerSize); p.Header.Lower != want {
		t.Errorf("Lower = %d, want %d", p.Header.Lower, want)
	}

	lp := readLP(t, p, 0)
	if want := (decodedLP{PageSize - len(data), LPNormal, len(data)}); lp != want {
		t.Errorf("line pointer = %+v, want %+v", lp, want)
	}
	if got := tupleBytes(p, lp); !bytes.Equal(got, data) {
		t.Errorf("tuple bytes = %q, want %q", got, data)
	}
	// Data sits flush against the end of the page.
	if got := p.Data[len(p.Data)-len(data):]; !bytes.Equal(got, data) {
		t.Errorf("tail of page = %q, want %q", got, data)
	}
}

func TestAddTuple_MultipleTuples(t *testing.T) {
	p := GetNewPage()
	tuples := [][]byte{
		[]byte("first"),
		[]byte("second tuple"),
		[]byte("3"),
		bytes.Repeat([]byte{0xAB}, 100),
	}

	expectedUpper := PageSize
	for i, data := range tuples {
		slot, err := p.AddTuple(data)
		if err != nil {
			t.Fatalf("tuple %d: unexpected error: %v", i, err)
		}
		if slot != i {
			t.Errorf("tuple %d: slot = %d, want %d", i, slot, i)
		}

		expectedUpper -= len(data)
		if int(p.Header.Upper) != expectedUpper {
			t.Errorf("tuple %d: Upper = %d, want %d", i, p.Header.Upper, expectedUpper)
		}
		if want := HeaderSize + (i+1)*LinePointerSize; int(p.Header.Lower) != want {
			t.Errorf("tuple %d: Lower = %d, want %d", i, p.Header.Lower, want)
		}
	}

	// Every slot still points at its own, uncorrupted data.
	for i, data := range tuples {
		lp := readLP(t, p, i)
		if lp.Flags != LPNormal || lp.Length != len(data) {
			t.Errorf("slot %d: line pointer = %+v, want len %d flags %d", i, lp, len(data), LPNormal)
			continue
		}
		if got := tupleBytes(p, lp); !bytes.Equal(got, data) {
			t.Errorf("slot %d: tuple = %q, want %q", i, got, data)
		}
	}
}

func TestAddTuple_ExactFit(t *testing.T) {
	p := GetNewPage()
	free := int(p.Header.Upper - p.Header.Lower)
	data := bytes.Repeat([]byte{0x01}, free-LinePointerSize) // tuple + its LP fill the page exactly
	slot, err := p.AddTuple(data)
	if err != nil {
		t.Fatalf("tuple of %d bytes should fit exactly in %d free bytes, got error: %v", len(data), free, err)
	}
	if slot != 0 {
		t.Errorf("slot = %d, want 0", slot)
	}
	if p.Header.Lower != p.Header.Upper {
		t.Errorf("after exact fit, Lower (%d) should equal Upper (%d)", p.Header.Lower, p.Header.Upper)
	}
}

func TestAddTuple_TooLarge(t *testing.T) {
	p := GetNewPage()
	free := int(p.Header.Upper - p.Header.Lower)
	before := *p

	_, err := p.AddTuple(make([]byte, free-LinePointerSize+1))
	if !errors.Is(err, ErroPageFull) {
		t.Fatalf("err = %v, want ErroPageFull", err)
	}
	if *p != before {
		t.Error("page was modified by a failed AddTuple")
	}
}

func TestAddTuple_FillsUntilFull(t *testing.T) {
	p := GetNewPage()
	data := bytes.Repeat([]byte{0x7F}, 100)
	perTuple := len(data) + LinePointerSize
	wantCount := (PageSize - HeaderSize) / perTuple // 8168 / 104 = 78

	count := 0
	for {
		slot, err := p.AddTuple(data)
		if errors.Is(err, ErroPageFull) {
			break
		}
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if slot != count {
			t.Fatalf("slot = %d, want %d", slot, count)
		}
		count++
		if count > wantCount {
			t.Fatalf("inserted %d tuples, more than the %d that can fit", count, wantCount)
		}
	}

	if count != wantCount {
		t.Errorf("inserted %d tuples, want %d", count, wantCount)
	}
	if p.Header.Lower > p.Header.Upper {
		t.Errorf("Lower (%d) crossed Upper (%d)", p.Header.Lower, p.Header.Upper)
	}
}
