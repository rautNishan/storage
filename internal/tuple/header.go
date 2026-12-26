package tuple

const TupleHeaderSize = 23

type TupleHeader struct {
	Xmin      uint32      // transaction that inserted this row
	Xmax      uint32      // transaction that deleted it (0 = not deleted)
	Cid       uint32      // command within the transaction (shared with t_xvac)
	Ctid      ItemPointer // location of this row, or of its newer version
	Infomask2 uint16      // number of columns + flags
	Infomask  uint16      // flags, such as HASNULL
	Hoff      uint8       // where the column data starts
}

// ItemPointer is 6 bytes: which page, and which slot in it.
type ItemPointer struct {
	BlockHi uint16 // top 16 bits of the page number
	BlockLo uint16 // low 16 bits of the page number
	Slot    uint16
}

type Tuple struct {
	Header     TupleHeader
	NullBitMap []byte
	Data       []byte
}

func NewTuple() *Tuple {
	return &Tuple{
		Header: TupleHeader{
			Xmin: uint32(0),
			Xmax: uint32(0),
			Cid:  uint32(0),
			Ctid: ItemPointer{
				BlockHi: 0,
				BlockLo: 0,
				Slot:    0,
			},
			Infomask2: uint16(0),
			Infomask:  uint16(0),
			Hoff:      uint8(24),
		},
	}
}
