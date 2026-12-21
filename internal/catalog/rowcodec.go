package catalog

// TEMPORARY stand-in for roadmap step 3 (internal/tuple). Bootstrap has to
// turn a row of values into bytes, and that package doesn't exist yet.
// When you build step 3, replace encodeRow/decodeRow with it.
//
// Row layout (little-endian, no NULL support yet):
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

	"github.com/rautNishan/storage/internal"
)

var ErrBadRow = errors.New("bad row")

func encodeRow(meta internal.TableMetaData, values []any) ([]byte, error) {
	if len(values) != len(meta.Columns) {
		return nil, fmt.Errorf("%w: %d values for %d columns", ErrBadRow, len(values), len(meta.Columns))
	}
	buf := binary.LittleEndian.AppendUint16(nil, uint16(len(values)))
	//[2byte] inside buffer contains len of values
	for i, col := range meta.Columns {
		ok := false
		switch col.Type {
		case internal.TypeInt32:
			var v int32
			if v, ok = values[i].(int32); ok {
				buf = binary.LittleEndian.AppendUint32(buf, uint32(v))
			}
		case internal.TypeInt64:
			var v int64
			if v, ok = values[i].(int64); ok {
				buf = binary.LittleEndian.AppendUint64(buf, uint64(v))
			}
		case internal.TypeBool:
			var v bool
			if v, ok = values[i].(bool); ok {
				b := byte(0)
				if v {
					b = 1
				}
				buf = append(buf, b)
			}
		case internal.TypeText:
			var v string
			if v, ok = values[i].(string); ok {
				buf = binary.LittleEndian.AppendUint32(buf, uint32(len(v)))
				buf = append(buf, v...)
			}
		default:
			return nil, fmt.Errorf("%w: column %q has unknown type %d", ErrBadRow, col.Name, col.Type)
		}
		if !ok {
			return nil, fmt.Errorf("%w: column %q: got %T", ErrBadRow, col.Name, values[i])
		}
	}
	return buf, nil
}

func decodeRow(meta internal.TableMetaData, data []byte) ([]any, error) {
	pos := 0
	take := func(n int) ([]byte, error) {
		if n < 0 || pos+n > len(data) {
			return nil, fmt.Errorf("%w: truncated at byte %d", ErrBadRow, pos)
		}
		b := data[pos : pos+n]
		pos += n
		return b, nil
	}

	b, err := take(2)
	if err != nil {
		return nil, err
	}
	if n := int(binary.LittleEndian.Uint16(b)); n != len(meta.Columns) {
		return nil, fmt.Errorf("%w: row has %d columns, %s has %d", ErrBadRow, n, meta.Name, len(meta.Columns))
	}

	values := make([]any, len(meta.Columns))
	for i, col := range meta.Columns {
		switch col.Type {
		case internal.TypeInt32:
			if b, err = take(4); err == nil {
				values[i] = int32(binary.LittleEndian.Uint32(b))
			}
		case internal.TypeInt64:
			if b, err = take(8); err == nil {
				values[i] = int64(binary.LittleEndian.Uint64(b))
			}
		case internal.TypeBool:
			if b, err = take(1); err == nil {
				values[i] = b[0] != 0
			}
		case internal.TypeText:
			if b, err = take(4); err == nil {
				if b, err = take(int(binary.LittleEndian.Uint32(b))); err == nil {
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
