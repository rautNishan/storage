package catalog

import (
	"fmt"
	"os"
	"unsafe"

	"github.com/rautNishan/storage/internal"
	"github.com/rautNishan/storage/internal/page"
	"github.com/rautNishan/storage/internal/tuple"
)

// https://www.postgresql.org/docs/current/catalog-pg-class.html

// TODO need to optimize this function
func ReadPGClass(dataDir string) ([][]any, error) {
	//We already know which file to read
	file, err := os.Open(dataDir)
	if err != nil {
		return nil, err
	}
	buff := make([]byte, 8*1024)
	_, err = file.Read(buff)
	if err != nil {
		return nil, err
	}
	p := (*page.Page)(unsafe.Pointer(&buff[0])) //From starting till the size of page
	//Now convert this whole 8KB read to the page
	//Find how many line pointers are there in this page
	totalLinePointers := (uint32(p.Header.Lower) - uint32(page.HeaderSize)) / page.LinePointerSize
	//Need to change this
	var rows [][]any
	for i := 0; i < int(totalLinePointers); i++ {
		data, err := p.GetTuple(i)
		if err != nil {
			fmt.Printf("Error while getting tuple %v\n", err)
			return nil, err
		}
		row, err := tuple.DecodeRow(internal.PgClassMeta, data)
		fmt.Printf("This is row: %v\n", row)
		if err != nil {
			fmt.Printf("This is error: %v\n", err)
			return nil, err
		}
		rows = append(rows, row)
	}
	fmt.Printf("This is final row: %v\n", rows)
	return rows, nil
}
