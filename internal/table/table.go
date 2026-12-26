package table

import (
	"fmt"

	"github.com/rautNishan/storage/internal/page"
	"github.com/rautNishan/storage/internal/tuple"
)

const FileSizePerTable = 1 << 30                                   // 1 GiB = 1,073,741,824 bytes
const PageContainsInASingleFile = FileSizePerTable / page.PageSize // 131,072
const BASE = "/base"                                               // This is where your actual tables and indexes are. There is one subdirectory per database, named by the database's OID

type Table struct {
	SpcOid  uint32 //Tablespace
	DbOid   uint32 // 1 For now
	Relnode uint32
}

func (t *Table) GetPage(pageNumber int) (*page.Page, error) {
	fileNum, offset := locatePage(pageNumber)
	fmt.Printf("This is filenumber: %d and this is offset: %d\n", fileNum, offset)

	return nil, nil
}

func locatePage(pageNumber int) (fileNumber int, offset int64) {
	filesNumber := pageNumber / PageContainsInASingleFile
	pageInFile := pageNumber % PageContainsInASingleFile
	offset = int64(pageInFile * page.PageSize)
	return filesNumber, offset
}

func CreateNewTable() {

}

func GetItemFromTable(tableMeta tuple.TableMetaData) {

}

func PutItemInPable(tableMeta tuple.TableMetaData) {

}
