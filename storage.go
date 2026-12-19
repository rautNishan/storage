// Package storage is the public API of the storage engine.
package storage

import (
	"github.com/rautNishan/storage/internal"
	"github.com/rautNishan/storage/internal/table"
)

// Aliases, so callers outside this module can use these types
// without importing the internal packages.
type (
	Table         = table.Table
	ColType       = internal.ColType
	Column        = internal.Column
	TableMetaData = internal.TableMetaData
)

const (
	TypeInt32 = internal.TypeInt32
	TypeInt64 = internal.TypeInt64
	TypeText  = internal.TypeText
	TypeBool  = internal.TypeBool
)

func GetTable(tableName string) *Table {
	//Get table name from the catalog
	return &Table{}
}

func CreateNewTable(tableMeta TableMetaData) {

}
