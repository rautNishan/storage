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
	Oid     uint32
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
	table, err := openTable(tname)
	if err != nil {
		return nil, err
	}
	return table, nil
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
		Oid:     internal.PgClassOid,
		DbOid:   1,
		Relnode: internal.PgClassOid,
	}
}

func GetPgAttributeTable() *Table {
	return &Table{
		Oid:     internal.PgAttributeOid,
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

func openTable(tableName string) (*Table, error) {
	pgClassRow, err := getPgClassRows()
	if err != nil {
		return nil, err
	}
	for _, row := range pgClassRow {
		if row[1].(string) == tableName {
			return &Table{
				Oid:     uint32(row[0].(int32)),
				DbOid:   1,
				Relnode: uint32(row[2].(int32)),
			}, nil
		}
	}
	return nil, fmt.Errorf("Relation not found")
}

func (t *Table) readTable() (*internal.ReadTableReturnType, error) {
	pgClassRow, err := getPgClassRows()
	if err != nil {
		return nil, err
	}
	PgAttributeRow, err := getPgAttributeRow()
	if err != nil {
		return nil, err
	}
	var tableMetaData internal.TableMetaData
	for _, cols := range PgAttributeRow {
		if cols[0].(int32) == int32(t.Oid) {
			// Safe to index directly: DecodeRow returns values in the fixed column order
			// of PgAttributeMeta (attrelid, attname, atttypid, attnum).
			tableMetaData.Columns = append(tableMetaData.Columns, internal.Column{
				Type:     internal.ColType(cols[2].(int32)),
				Name:     cols[1].(string),
				Position: cols[3].(int32),
			})
		}
	}
	var tableRows [][]any
	for _, row := range pgClassRow {
		if row[0].(int32) == int32(t.Oid) {
			tableMetaData.Name = row[1].(string) //We know the position becasue of the bootstrap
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
	return &returnValue, nil
}

func RelationPath(dataDir string, dbOid, relOid uint32) string {
	return filepath.Join(dataDir, "base", strconv.FormatUint(uint64(dbOid), 10), strconv.FormatUint(uint64(relOid), 10))
}
