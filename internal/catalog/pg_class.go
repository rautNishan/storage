package catalog

import (
	"fmt"
	"os"
	"unsafe"

	"github.com/rautNishan/storage/internal/page"
	"github.com/rautNishan/storage/internal/tuple"
)

// https://www.postgresql.org/docs/current/catalog-pg-class.html

type PGClass struct {
	Oid         uint32
	RelName     string
	RelFileNode uint32
	RelKind     string
}

// TODO need to optimize this function
func ReadPGClass(dataDir string) ([]PGClass, error) {
	//We already know which file to read
	file, err := os.Open(dataDir)
	if err != nil {
		return nil, err
	}
	buff := make([]byte, 8*1024)
	n, err := file.Read(buff)
	if err != nil {
		return nil, err
	}
	p := (*page.Page)(unsafe.Pointer(&buff[0])) //From starting till the size of page
	fmt.Printf("Read n bytes: %d\n", n)
	//Now convert this whole 8KB read to the page
	fmt.Printf("This is the page that it read: %v\n", p)
	fmt.Printf("This is header upper: %d\n", p.Header.Upper)
	//Find how many line pointers are there in this page
	totalLinePointers := (uint32(p.Header.Lower) - uint32(page.HeaderSize)) / page.LinePointerSize
	fmt.Printf("Total line pointers in this page: %d\n", totalLinePointers)
	var pg_classes_row []PGClass
	for i := 0; i < int(totalLinePointers); i++ {
		data, err := p.GetTuple(i)
		if err != nil {
			return nil, err
		}
		fmt.Printf("This is tupele: %v\n", data)
		row, err := tuple.DecodeRow(PgClassMeta, data)
		if err != nil {
			fmt.Printf("This is error: %v\n", err)
			return nil, err
		}
		fmt.Printf("This is row: %v\n", row)
		// pg_class := (*PGClass)(unsafe.Pointer(&row[0]))
		// fmt.Printf("This is pg class: %v\n", pg_class)
		pgClass := PGClass{
			Oid:         uint32(row[0].(int32)),
			RelName:     row[1].(string),
			RelFileNode: uint32(row[2].(int32)),
			RelKind:     row[3].(string),
		}
		pg_classes_row = append(pg_classes_row, pgClass)
	}
	return pg_classes_row, nil
}
