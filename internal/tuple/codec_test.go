package tuple

import (
	"encoding/binary"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
	"unsafe"
)

func TestRowCodec_RoundTrip(t *testing.T) {
	meta := TableMetaData{Name: "t", Columns: []Column{
		{Type: TypeInt32, Name: "a"},
		{Type: TypeInt64, Name: "b"},
		{Type: TypeBool, Name: "c"},
		{Type: TypeText, Name: "d"},
		{Type: TypeText, Name: "e"},
	}}
	in := []any{int32(-7), int64(1 << 40), true, "Nishan", ""}

	data, err := EncodeRow(meta, in)
	if err != nil {
		t.Fatalf("EncodeRow: %v", err)
	}
	out, err := DecodeRow(meta, data)
	if err != nil {
		t.Fatalf("DecodeRow: %v", err)
	}
	if !reflect.DeepEqual(in, out) {
		t.Errorf("round trip = %v, want %v", out, in)
	}

	if _, err := DecodeRow(meta, data[:len(data)-1]); !errors.Is(err, ErrBadRow) {
		t.Errorf("truncated row: err = %v, want ErrBadRow", err)
	}
	if _, err := EncodeRow(meta, []any{"wrong", int64(1), true, "x", "y"}); !errors.Is(err, ErrBadRow) {
		t.Errorf("wrong type: err = %v, want ErrBadRow", err)
	}
}

const rowHeaderSize = 24 // 23-byte header + 1 byte of padding

func metaOf(types ...ColType) TableMetaData {
	meta := TableMetaData{Name: "t"}
	for i, typ := range types {
		meta.Columns = append(meta.Columns, Column{Type: typ, Name: string(rune('a' + i))})
	}
	return meta
}

func mustEncode(t *testing.T, meta TableMetaData, values []any) []byte {
	t.Helper()
	data, err := EncodeRow(meta, values)
	if err != nil {
		t.Fatalf("EncodeRow: %v", err)
	}
	return data
}

func TestEncodeDecodeRow_Values(t *testing.T) {
	tests := []struct {
		name   string
		meta   TableMetaData
		values []any
	}{
		{"int32 limits", metaOf(TypeInt32, TypeInt32, TypeInt32), []any{int32(math.MinInt32), int32(0), int32(math.MaxInt32)}},
		{"int64 limits", metaOf(TypeInt64, TypeInt64, TypeInt64), []any{int64(math.MinInt64), int64(0), int64(math.MaxInt64)}},
		{"bools", metaOf(TypeBool, TypeBool), []any{true, false}},
		{"empty text between columns", metaOf(TypeInt32, TypeText, TypeInt32), []any{int32(1), "", int32(2)}},
		{"multi-byte text", metaOf(TypeText), []any{"नमस्ते 🚀"}},
		{"text with zero byte", metaOf(TypeText), []any{"a\x00b"}},
		{"long text", metaOf(TypeText), []any{strings.Repeat("x", 10000)}},
		{"no columns", metaOf(), []any{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := DecodeRow(tt.meta, mustEncode(t, tt.meta, tt.values))
			if err != nil {
				t.Fatalf("DecodeRow: %v", err)
			}
			if !reflect.DeepEqual(got, tt.values) {
				t.Errorf("got %v, want %v", got, tt.values)
			}
		})
	}
}

func TestEncodeRow_Layout(t *testing.T) {
	data := mustEncode(t, metaOf(TypeInt32, TypeText, TypeBool), []any{int32(7), "hi", true})

	if got := binary.NativeEndian.Uint16(data[unsafe.Offsetof(TupleHeader{}.Infomask2):]); got != 3 {
		t.Errorf("Infomask2 = %d, want 3 columns", got)
	}
	if got := data[unsafe.Offsetof(TupleHeader{}.Hoff)]; got != rowHeaderSize {
		t.Errorf("Hoff = %d, want %d", got, rowHeaderSize)
	}
	if got := data[TupleHeaderSize]; got != 0 {
		t.Errorf("padding byte = %d, want 0", got)
	}

	want := binary.NativeEndian.AppendUint32(nil, 7)
	want = binary.NativeEndian.AppendUint32(want, 2) // text length
	want = append(want, 'h', 'i', 1)
	if got := data[rowHeaderSize:]; !reflect.DeepEqual(got, want) {
		t.Errorf("column data = %v, want %v", got, want)
	}
}

func TestEncodeRow_Errors(t *testing.T) {
	tests := []struct {
		name   string
		meta   TableMetaData
		values []any
	}{
		{"too few values", metaOf(TypeInt32, TypeInt32), []any{int32(1)}},
		{"too many values", metaOf(TypeInt32), []any{int32(1), int32(2)}},
		{"int instead of int32", metaOf(TypeInt32), []any{1}},
		{"int32 instead of int64", metaOf(TypeInt64), []any{int32(1)}},
		{"int instead of bool", metaOf(TypeBool), []any{1}},
		{"bytes instead of text", metaOf(TypeText), []any{[]byte("x")}},
		{"nil value", metaOf(TypeText), []any{nil}},
		{"unknown column type", metaOf(ColType(99)), []any{int32(1)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := EncodeRow(tt.meta, tt.values); !errors.Is(err, ErrBadRow) {
				t.Errorf("err = %v, want ErrBadRow", err)
			}
		})
	}
}

func TestDecodeRow_Truncated(t *testing.T) {
	meta := metaOf(TypeInt32, TypeInt64, TypeBool, TypeText)
	data := mustEncode(t, meta, []any{int32(1), int64(2), true, "hello"})

	// Cutting the row at any byte, header included, must fail.
	for n := range len(data) {
		if _, err := DecodeRow(meta, data[:n]); !errors.Is(err, ErrBadRow) {
			t.Errorf("first %d bytes: err = %v, want ErrBadRow", n, err)
		}
	}
}

func TestDecodeRow_Errors(t *testing.T) {
	row := mustEncode(t, metaOf(TypeInt32, TypeText), []any{int32(1259), "pg_class"})

	tests := []struct {
		name string
		meta TableMetaData
		data []byte
	}{
		{"trailing bytes", metaOf(TypeInt32, TypeText), append(row[:len(row):len(row)], 0)},
		{"column removed", metaOf(TypeInt32), row},
		{"column added", metaOf(TypeInt32, TypeText, TypeBool), row},
		{"int32 and text swapped", metaOf(TypeText, TypeInt32), row},
		{"unknown column type", metaOf(TypeInt32, ColType(99)), row},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := DecodeRow(tt.meta, tt.data); !errors.Is(err, ErrBadRow) {
				t.Errorf("err = %v, want ErrBadRow", err)
			}
		})
	}
}

// Rows don't store column names, so swapping two columns of the same type
// can't be detected: decoding succeeds with the values under the wrong names.
func TestDecodeRow_SameTypeSwapIsSilent(t *testing.T) {
	written := TableMetaData{Name: "t", Columns: []Column{{TypeText, "relname"}, {TypeText, "relkind"}}}
	swapped := TableMetaData{Name: "t", Columns: []Column{{TypeText, "relkind"}, {TypeText, "relname"}}}

	got, err := DecodeRow(swapped, mustEncode(t, written, []any{"pg_class", "r"}))
	if err != nil {
		t.Fatalf("DecodeRow: %v", err)
	}
	if got[0] != "pg_class" { // now labelled "relkind"
		t.Errorf("relkind = %v, want the misplaced value pg_class", got[0])
	}
}
