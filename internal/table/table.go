package table

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"unsafe"

	"github.com/rautNishan/storage/internal"
	"github.com/rautNishan/storage/internal/page"
	"github.com/rautNishan/storage/internal/tuple"
)

type Table struct {
	// SpcOid  uint32 //Tablespace
	DbOid   uint32 // 1 For now
	Relnode uint32
}

func GetTable(tname string) (*Table, error) {
	pgClassTable := GetPgClassTable()
	pgAttributeTable := GetPgAttributeTable()
	if tname == internal.PgClass {
		return pgClassTable, nil
	}
	if tname == internal.PgAttribute {
		return pgAttributeTable, nil
	}

	pgClassData, err := pgClassTable.readPgClassTable()
	if err != nil {
		return nil, err
	}
	fmt.Printf("This is pg class data: %v", pgClassData)
	return &Table{}, nil
}

// Todo get by page number
func (t *Table) GetPage() (*page.Page, error) {
	// fileNum, offset := locatePage(pageNumber)
	// fmt.Printf("This is filenumber: %d and this is offset: %d\n", fileNum, offset)
	file, err := os.Open(RelationPath("data", t.DbOid, t.Relnode))
	if err != nil {
		return nil, err
	}
	buff := make([]byte, page.PageSize)
	n, err := file.Read(buff)
	if err != nil {
		return nil, err
	}
	if n != page.PageSize {
		return nil, fmt.Errorf("Failed reading the whole page")
	}
	p := (*page.Page)(unsafe.Pointer(&buff[0]))
	if unsafe.Sizeof(*p) != page.PageSize {
		return nil, fmt.Errorf("Wrong page size")
	}
	return p, nil
}

func locatePage(pageNumber int) (fileNumber int, offset int64) {
	filesNumber := pageNumber / internal.PageContainsInASingleFile
	pageInFile := pageNumber % internal.PageContainsInASingleFile
	offset = int64(pageInFile * page.PageSize)
	return filesNumber, offset
}

// Default tables created at the bootstrap
func GetPgClassTable() *Table {
	return &Table{
		DbOid:   1,
		Relnode: internal.PgClassOid,
	}
}

func GetPgAttributeTable() *Table {
	return &Table{
		DbOid:   1,
		Relnode: internal.PgAttributeOid,
	}
}

func (t *Table) getPgClassRows() ([][]any, error) {
	var rows [][]any
	p, err := t.GetPage()
	if err != nil {
		return nil, err
	}
	tuples, err := p.GetTuples()
	for _, val := range tuples {
		tuple, err := tuple.DecodeRow(internal.PgClassMeta, val)
		if err != nil {
			return nil, err
		}
		rows = append(rows, tuple)
	}
	return rows, nil
}

func (t *Table) getPgAttributeRow() ([][]any, error) {
	var rows [][]any
	p, err := t.GetPage()
	if err != nil {
		return nil, err
	}
	tuples, err := p.GetTuples()
	for _, val := range tuples {
		tuple, err := tuple.DecodeRow(internal.PgAttributeMeta, val)
		if err != nil {
			return nil, err
		}
		rows = append(rows, tuple)
	}
	return rows, nil
}

func (t *Table) readPgClassTable() ([][]any, error) {

}

func (t *Table) readTable(toid int) ([][]any, error) {
	pgClassRow, err := t.getPgClassRows()
	if err != nil {
		return nil, err
	}
	PgAttributeRow, err := t.getPgAttributeRow()
	if err != nil {
		return nil, err
	}
	fmt.Printf("This is row from pg class: %v\n", pgClassRow)
	fmt.Printf("This is row from pg attribute: %v\n", PgAttributeRow)
	//First index will always return col
	var tableCols [][]any
	for _, cols := range PgAttributeRow {
		if cols[0].(int32) == int32(toid) {
			tableCols = append(tableCols, cols)
		}
	}
	names := make([]string, len(tableCols))
	for _, col := range tableCols {
		name := col[1].(string)
		position := col[3].(int32) // starts at 1
		names[position-1] = name   // slices start at 0
	}

	return nil, nil
}

func RelationPath(dataDir string, dbOid, relOid uint32) string {
	return filepath.Join(dataDir, "base", strconv.FormatUint(uint64(dbOid), 10), strconv.FormatUint(uint64(relOid), 10))
}
