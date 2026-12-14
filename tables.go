package storage

import "fmt"

const FileSizePerTable = 1 << 30                              // 1 GiB = 1,073,741,824 bytes
const PageContainsInASingleFile = FileSizePerTable / PageSize // 131,072
const BASE = "/base"                                          // This is where your actual tables and indexes are. There is one subdirectory per database, named by the database's OID

type ColType uint8

const (
	TypeInt32 ColType = iota + 1 // 1
	TypeInt64                    // 2
	TypeText                     // 3
	TypeBool                     // 4
)

type Table struct {
	SpcOid  uint32 //Tablespace
	DbOid   uint32 // 1 For now
	Relnode uint32
}

type Column struct {
	Type ColType
	Name string
}

type TableMetaData struct {
	Name    string
	Columns []Column
}

func GetTable(tableName string) *Table {
	//Get table name from the catalog
	return &Table{}
}

func (t *Table) GetPage(pageNumber int) (*Page, error) {
	fileNum, offset := locatePage(pageNumber)
	fmt.Printf("This is filenumber: %d and this is offset: %d\n", fileNum, offset)

	return nil, nil
}

func locatePage(pageNumber int) (fileNumber int, offset int64) {
	filesNumber := pageNumber / PageContainsInASingleFile
	pageInFile := pageNumber % PageContainsInASingleFile
	offset = int64(pageInFile * PageSize)
	return filesNumber, offset
}

func CreateNewTable(tableMeta TableMetaData) {
	// So right now my defalt database is 1
	// So my default table oid will be 0 for now
	// In future we will need to save these so we can increment these values as well

	//Create a catalog for this table (Save in disk)
	fmt.Printf("This is table metadata: %v", tableMeta)
	DbOid := 1    // This needs to be change
	TableOid := 1 //This also need to be change
	SpcOid := 1   //Default table namespace

}

//https://www.postgresql.org/docs/current/catalogs-overview.html
