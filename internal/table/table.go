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

	pgClassValue, err := readTable(int(internal.PgClassOid))
	if err != nil {
		return nil, err
	}
	fmt.Printf("Values: %v\n", pgClassValue)
	relationPosition := pgClassValue.TableMetaData.Name
	// cols := pgClassValue[0]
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

func getPgClassRows() ([][]any, error) {
	var rows [][]any
	t := GetPgClassTable()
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

func getPgAttributeRow() ([][]any, error) {
	var rows [][]any
	t := GetPgAttributeTable()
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

// func (t *Table) readPgClassTable() ([][]any, error) {

// }

func readTable(toid int) (*internal.ReadTableReturnType, error) {
	pgClassRow, err := getPgClassRows()
	if err != nil {
		return nil, err
	}
	PgAttributeRow, err := getPgAttributeRow()
	if err != nil {
		return nil, err
	}
	fmt.Printf("This is row from pg attribute: %v\n", PgAttributeRow)
	//First index will always return col

	var tableMetaData internal.TableMetaData
	for _, cols := range PgAttributeRow {
		if cols[0].(int32) == int32(toid) {
			tableMetaData.Columns = append(tableMetaData.Columns, internal.Column{
				Type:     internal.ColType(cols[2].(int32)),
				Name:     cols[1].(string),
				Position: cols[3].(int32),
			})
		}
	}
	fmt.Printf("This is table metadata: %v\n", tableMetaData)
	var tableRows [][]any
	for _, row := range pgClassRow {
		if row[0].(int32) == int32(toid) {
			tableRows = append(tableRows, row)
			break //Because pg class contains only one info per table
		}
	}
	if len(tableRows) > 0 && len(tableRows[0]) != len(tableMetaData.Columns) {
		return nil, fmt.Errorf("Col does not match with rows")
	}
	var returnValue internal.ReadTableReturnType
	returnValue.TableMetaData = tableMetaData
	returnValue.Rows = tableRows
	// fmt.Printf("Values: %v\n", returnValue)
	return &returnValue, nil
}

func RelationPath(dataDir string, dbOid, relOid uint32) string {
	return filepath.Join(dataDir, "base", strconv.FormatUint(uint64(dbOid), 10), strconv.FormatUint(uint64(relOid), 10))
}
