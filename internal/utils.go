package internal

import (
	"github.com/rautNishan/storage/internal/page"
)

const FileSizePerTable = 1 << 30                                   // 1 GiB = 1,073,741,824 bytes
const PageContainsInASingleFile = FileSizePerTable / page.PageSize // 131,072
const BASE = "/base"

// This is where your actual tables and indexes are. There is one subdirectory per database, named by the database's OID
const PgClass string = "pg_class"
const PgAttribute string = "pg_attribute"
const PgClassOid uint32 = 1259
const PgAttributeOid uint32 = 1249

var PgClassMeta = TableMetaData{
	Name: PgClass,
	Columns: []Column{
		{Type: TypeInt32, Name: "oid"},
		{Type: TypeText, Name: "relname"},
		{Type: TypeInt32, Name: "relfilenode"},
		{Type: TypeText, Name: "relkind"},
	},
}

var PgAttributeMeta = TableMetaData{
	Name: PgAttribute,
	Columns: []Column{
		{Type: TypeInt32, Name: "attrelid"}, // OID of the table this column belongs to
		{Type: TypeText, Name: "attname"},   // column name
		{Type: TypeInt32, Name: "atttypid"}, // the column's ColType
		{Type: TypeInt32, Name: "attnum"},   // column position, 1-based
	},
}

type ColType uint8

const (
	TypeInt32 ColType = iota + 1 // 1
	TypeInt64                    // 2
	TypeText                     // 3
	TypeBool                     // 4
)

type Column struct {
	Type     ColType
	Name     string
	Position int32
}

type TableMetaData struct {
	Name    string
	Columns []Column
}

type ReadTableReturnType struct {
	TableMetaData TableMetaData
	Rows          [][]any
}
