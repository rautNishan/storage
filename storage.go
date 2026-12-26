// Package storage is the public API of the storage engine.
package storage

import (
	"github.com/rautNishan/storage/internal/table"
	"github.com/rautNishan/storage/internal/tuple"
)

// Aliases, so callers outside this module can use these types
// without importing the table packages.
type (
	Table         = table.Table
	ColType       = tuple.ColType
	Column        = tuple.Column
	TableMetaData = tuple.TableMetaData
)

const (
	TypeInt32 = tuple.TypeInt32
	TypeInt64 = tuple.TypeInt64
	TypeText  = tuple.TypeText
	TypeBool  = tuple.TypeBool
)

func GetTable(tableName string) *Table {
	//Get table name from the catalog
	return &Table{}
}

func CreateNewTable(tableMeta TableMetaData) {

}
