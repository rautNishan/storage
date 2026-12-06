package storage

const PageSize = 8192

// 24 bytes
type Header struct {
	LSN             uint64
	Checksum        uint16
	Flags           uint16
	Lower           uint16
	special         uint16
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
