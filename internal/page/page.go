package page

import (
	"encoding/binary"
	"errors"
	"fmt"
	"unsafe"
)

// Reference: https://www.postgresql.org/docs/current/storage-page-layout.html
const PageSize = 8192
const PageVersion = 1
const HeaderSize = 24
const LinePointerSize = 4
const LPNormal = 1

// 24 bytes
type Header struct {
	LSN             uint64
	Checksum        uint16
	Flags           uint16
	Lower           uint16
	Upper           uint16
	Special         uint16
	PageSizeVersion uint16
	PruneXID        uint32
}

// 4 bytes: offset 15bit | flags 2bit | lenght 15bit
type LinePointer uint32

// 8kb
type Page struct {
	Header Header
	Data   [PageSize - HeaderSize]byte //This data contains line pointers + free space + tuples
}

// Compile-time check: fails to build if Page is not exactly PageSize bytes
// (catches padding or a wrong Data length). Do not remove.
var _ [PageSize]byte = [unsafe.Sizeof(Page{})]byte{}

func GetNewPage() *Page {
	return &Page{
		Header: Header{
			LSN:             0,                        // No WAL record has changed this page yet
			Checksum:        0,                        // Computed only when the page is written to disk
			Flags:           0,                        // No hints are set yet
			Lower:           HeaderSize,               // Offset to start of free space
			Upper:           PageSize,                 // Offset to end of free space
			Special:         PageSize,                 // Offset to start of special space
			PageSizeVersion: (PageSize | PageVersion), // Page size and layout version number information
			PruneXID:        0,                        //
		},
	}
}

var ErroPageFull = errors.New("Page is full")

// In memory
func (p *Page) AddTuple(data []byte) (int, error) {
	if p.fitsInPage(len(data)) {
		return 0, ErroPageFull //Needs to create a new page if it does not fit
	}

	offset := int(p.Header.Upper) - len(data)
	copy(p.Data[offset-HeaderSize:], data)
	p.writeLinePointer(offset, len(data))

	//Slot number = which line pointer this is (0, 1, 2, ...).
	slot := (int(p.Header.Lower) - HeaderSize) / LinePointerSize
	p.Header.Upper -= uint16(len(data))
	p.Header.Lower += uint16(4)
	// p.flush(path)
	return slot, nil
}

func (p *Page) GetTuple(slot int) ([]byte, error) { //Gives the raw data
	slots := (int(p.Header.Lower) - HeaderSize) / LinePointerSize
	if slot < 0 || slot >= slots {
		return nil, fmt.Errorf("slot %d out of range, page has %d", slot, slots)
	}
	pos := LinePointerSize * slot
	linePointer := p.Data[pos : pos+LinePointerSize]
	offset, flag, length := p.getLinePointerValues(binary.NativeEndian.Uint32(linePointer))
	if flag != LPNormal {
		return nil, fmt.Errorf("slot %d is not in use", slot)
	}
	start := int(offset) - HeaderSize
	end := start + int(length)
	if start < 0 || end > len(p.Data) {
		return nil, fmt.Errorf("slot %d has a bad line pointer\n", slot)
	}
	return p.Data[start:end:end], nil
}

// This will return all the tuples from that page (SEQ search)
func (p *Page) GetTuples() ([][]byte, error) {
	var tuples [][]byte
	totalLinePointers := (p.Header.Lower - HeaderSize) / LinePointerSize
	if totalLinePointers == 0 {
		return nil, fmt.Errorf("There are no data")
	}
	for i := 0; i <= int(totalLinePointers); i++ {
		lpStart := i * LinePointerSize
		lpEnd := lpStart + LinePointerSize
		linePointer := p.Data[lpStart:lpEnd]
		offset, _, length := p.getLinePointerValues(binary.NativeEndian.Uint32(linePointer))
		tupleStart := offset - HeaderSize
		tupleEnd := tupleStart + length
		tuples = append(tuples, p.Data[tupleStart:tupleEnd])
	}
	return tuples, nil
}

func (p *Page) getLinePointerValues(lp uint32) (offset, flag, length uint16) {
	offset = uint16(lp & 0x7FFF)    // low 15 bits
	flag = uint16((lp >> 15) & 0x3) // next 2 bits
	length = uint16(lp >> 17)       // top 15 bits
	return offset, flag, length
}

func (p *Page) fitsInPage(size int) bool {
	free := p.Header.Upper - p.Header.Lower
	return size+LinePointerSize > int(free)
}

// 4 bytes: offset 15bit | flags 2bit | lenght 15bit
func (p *Page) writeLinePointer(offset, size int) {
	var linePointer LinePointer = 0
	//Offset (Where new data will start from which means the start of the free space)
	linePointer = linePointer | LinePointer(offset)
	/*
		bp:31.20 19 18 17 16 15 14 13 12 11 10  9  8  7  6  5  4  3  2  1  0 (Where bp is the bit position till 31)
		     +--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
		lp   | 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0|
		8184 | 0| 0| 0| 0| 0| 0| 0| 0| 1| 1| 1| 1| 1| 1| 1| 1| 1| 1| 0| 0| 0|
		     +--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
		OR → | 0| 0| 0| 0| 0| 0| 0| 0| 1| 1| 1| 1| 1| 1| 1| 1| 1| 1| 0| 0| 0|
		     +--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
		                             └────────────── offset (position 0–14) ┘
	*/

	status := LinePointer(LPNormal)
	status = status << 15
	/*
		bp:31 20 19 18 17 16 15 14 13 12 11 10  9  8  7  6  5  4  3  2  1  0
		     +--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
		1<<15| 0| 0| 0| 0| 0| 1| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0|
		     +--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
		                      ↑
		               moved 15 places
	*/

	linePointer = (linePointer) | status
	/*
		bp:31 20 19 18 17 16 15 14 13 12 11 10  9  8  7  6  5  4  3  2  1  0
		     +--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
		lp   | 0| 0| 0| 0| 0| 0| 0| 0| 1| 1| 1| 1| 1| 1| 1| 1| 1| 1| 0| 0| 0|
		1<<15| 0| 0| 0| 0| 0| 1| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0|
		     +--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
		OR → | 0| 0| 0| 0| 0| x1| 0| 0| 1| 1| 1| 1| 1| 1| 1| 1| 1| 1| 0| 0| 0|
		     +--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
		                   └─┬─┘└──────────── offset (unchanged) ───────────┘
		                   status
	*/

	linePointer = linePointer | LinePointer(size)<<17
	// For this lets assume size is 10
	/*
		bp:31   20 19 18 17 16 15 14 13 12 11 10  9  8  7  6  5  4  3  2  1  0
			     +--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
		10<<17   | 1| 0| 1| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0|
			     +--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+

		bp:31  20 19 18 17 16 15 14 13 12 11 10  9  8  7  6  5  4  3  2  1  0
			   +--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
		lp     | 0| 0| 0| 0| 0| 1| 0| 0| 1| 1| 1| 1| 1| 1| 1| 1| 1| 0| 1| 1| 0|
		10<<17 | 1| 0| 1| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0| 0|
				+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
		OR →    | 1| 0| 1| 0| 0| 1| 0| 0| 1| 1| 1| 1| 1| 1| 1| 1| 1| 0| 1| 1| 0|
				+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
				└─ length ─┘└status┘└──────────── offset ──────────────────────┘
				(17–31)    (15–16)              (0–14)
	*/

	place := p.Data[p.Header.Lower-HeaderSize : p.Header.Lower-HeaderSize+LinePointerSize] //Why minus because we have (Data [PageSize - 24]byte)
	// Split the 32-bit number into 4 bytes and store them,
	// smallest byte first (native-endian).
	binary.NativeEndian.PutUint32(place, uint32(linePointer))
}

// WARNING: this uses unsafe to view the Page struct's in-memory layout as
// bytes. What you get is exactly how the CPU stores the struct, not a
// defined on-disk format.
func (p *Page) Bytes() []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(p)), PageSize)
}

// Write the whole page in disk
//Need to work on this
// func (p *Page) flush(path string) error {
// 	data := p.Bytes()
// 	fmt.Printf("Size of data: %d\n", len(data))
// 	//If it is greater than one GB need to create new file
// 	err := os.WriteFile(path, data, 0644)
// 	if err != nil {
// 		fmt.Printf("Error while flushing in disk: %v\n", err)
// 		return err
// 	}
// 	return nil
// }
