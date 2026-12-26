package tuple

import (
	"errors"
	"reflect"
	"testing"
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
