package tuple

// Row layout (native byte order, no NULL support yet):
//
//	natts uint16              number of columns
//	then each column in order:
//	  Int32 → 4 bytes
//	  Int64 → 8 bytes
//	  Bool  → 1 byte (0/1)
//	  Text  → uint32 length + bytes

import (
	"encoding/binary"
	"errors"
	"fmt"
	"unsafe"

	"github.com/rautNishan/storage/internal"
)

var ErrBadRow = errors.New("bad row")

func EncodeRow(meta internal.TableMetaData, values []any) ([]byte, error) {
	if len(values) != len(meta.Columns) {
		return nil, fmt.Errorf("%w: %d values for %d columns", ErrBadRow, len(values), len(meta.Columns))
	}
	tuple := NewTuple()
	tuple.Header.Infomask2 = uint16(len(values)) //Only stores the counts not flags
	// buf := binary.NativeEndian.AppendUint16(nil, uint16(len(values)))
	for i, col := range meta.Columns {
		ok := false
		switch col.Type {
		case internal.TypeInt32:
			var v int32
			if v, ok = values[i].(int32); ok {
				tuple.Data = binary.NativeEndian.AppendUint32(tuple.Data, uint32(v))
			}
		case internal.TypeInt64:
			var v int64
			if v, ok = values[i].(int64); ok {
				tuple.Data = binary.NativeEndian.AppendUint64(tuple.Data, uint64(v))
			}
		case internal.TypeBool:
			var v bool
			if v, ok = values[i].(bool); ok {
				b := byte(0)
				if v {
					b = 1
				}
				tuple.Data = append(tuple.Data, b)
			}
		case internal.TypeText:
			var v string
			if v, ok = values[i].(string); ok {
				tuple.Data = binary.NativeEndian.AppendUint32(tuple.Data, uint32(len(v)))
				tuple.Data = append(tuple.Data, v...)
			}
		default:
			return nil, fmt.Errorf("%w: column %q has unknown type %d", ErrBadRow, col.Name, col.Type)
		}
		if !ok {
			return nil, fmt.Errorf("%w: column %q: got %T", ErrBadRow, col.Name, values[i])
		}
	}
	buff := unsafe.Slice((*byte)(unsafe.Pointer(&tuple.Header)), TupleHeaderSize)
	for len(buff) < int(tuple.Header.Hoff) {
		buff = append(buff, 0) //Padding [Header (23byte)][0 1byte padding][data]
	}
	//So header size is 24
	buff = append(buff, tuple.Data...)
	return buff, nil
}

func DecodeRow(meta internal.TableMetaData, data []byte) ([]any, error) {
	pos := 0
	take := func(n int) ([]byte, error) {
		if n < 0 || pos+n > len(data) {
			return nil, fmt.Errorf("%w: truncated at byte %d", ErrBadRow, pos)
		}
		b := data[pos : pos+n]
		pos += n
		return b, nil
	}
	b, err := take(24) //(Taking the header size)//Without the null bit map
	if err != nil {
		return nil, err
	}
	tupleHeader := (*TupleHeader)(unsafe.Pointer(&b[0]))
	if unsafe.Sizeof(*tupleHeader) != TupleHeaderSize+1 { //+1 for the padding
		return nil, fmt.Errorf("Tuple header size missmatched")
	}
	if tupleHeader.Infomask2 != uint16(len(meta.Columns)) {
		return nil, fmt.Errorf("%w: row has %d columns, %s has %d", ErrBadRow, tupleHeader.Infomask2, meta.Name, len(meta.Columns))

	}
	values := make([]any, len(meta.Columns))
	for i, col := range meta.Columns {
		switch col.Type {
		case internal.TypeInt32:
			if b, err = take(4); err == nil {
				values[i] = int32(binary.NativeEndian.Uint32(b))
			}
		case internal.TypeInt64:
			if b, err = take(8); err == nil {
				values[i] = int64(binary.NativeEndian.Uint64(b))
			}
		case internal.TypeBool:
			if b, err = take(1); err == nil {
				values[i] = b[0] != 0
			}
		case internal.TypeText:
			if b, err = take(4); err == nil {
				if b, err = take(int(binary.NativeEndian.Uint32(b))); err == nil {
					values[i] = string(b)
				}
			}
		default:
			err = fmt.Errorf("%w: column %q has unknown type %d", ErrBadRow, col.Name, col.Type)
		}
		if err != nil {
			return nil, err
		}
	}
	if pos != len(data) {
		return nil, fmt.Errorf("%w: %d trailing bytes", ErrBadRow, len(data)-pos)
	}
	return values, nil
}
