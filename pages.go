package storage

import "fmt"

// Reference: https://www.postgresql.org/docs/current/storage-page-layout.html
const PageSize = 8192
const PageVersion = 1
const HeaderSize = 24
const LinePointerSize = 4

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
	Data   [PageSize - 24]byte //This data contains line pointers + free space + tuples
}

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

func (p *Page) AddTuple(data []byte) error {
	if p.fitsInPage(len(data)) {
		return fmt.Errorf("Cannot fit in the page")
	}
	return nil
}

func (p *Page) GetTuple(slot int) {

}

func (p *Page) fitsInPage(size int) bool {
	free := p.Header.Upper - p.Header.Lower
	return size+LinePointerSize <= int(free)
}
