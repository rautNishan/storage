// Package storage is the public API of the storage engine.
package storage

import (
	"github.com/rautNishan/storage/internal/catalog"
	"github.com/rautNishan/storage/internal/table"
)

// Aliases, so callers outside this module can use these types
// without importing the internal packages.
type (
	Table         = table.Table
	ColType       = catalog.ColType
	Column        = catalog.Column
	TableMetaData = catalog.TableMetaData
)

const (
	TypeInt32 = catalog.TypeInt32
	TypeInt64 = catalog.TypeInt64
	TypeText  = catalog.TypeText
	TypeBool  = catalog.TypeBool
)

func GetTable(tableName string) *Table {
	//Get table name from the catalog
	return &Table{}
}

func CreateNewTable(tableMeta TableMetaData) {

}
