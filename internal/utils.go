package internal

import (
	"github.com/rautNishan/storage/internal/page"
	"github.com/rautNishan/storage/internal/tuple"
)

const FileSizePerTable = 1 << 30                                   // 1 GiB = 1,073,741,824 bytes
const PageContainsInASingleFile = FileSizePerTable / page.PageSize // 131,072
const BASE = "/base"

// This is where your actual tables and indexes are. There is one subdirectory per database, named by the database's OID
const PgClass string = "pg_class"
const PgAttribute string = "pg_attribute"
const PgClassOid uint32 = 1259
const PgAttributeOid uint32 = 1249

var PgClassMeta = tuple.TableMetaData{
	Name: PgClass,
	Columns: []tuple.Column{
		{Type: tuple.TypeInt32, Name: "oid"},
		{Type: tuple.TypeText, Name: "relname"},
		{Type: tuple.TypeInt32, Name: "relfilenode"},
		{Type: tuple.TypeText, Name: "relkind"},
	},
}

var PgAttributeMeta = tuple.TableMetaData{
	Name: PgAttribute,
	Columns: []tuple.Column{
		{Type: tuple.TypeInt32, Name: "attrelid"}, // OID of the table this column belongs to
		{Type: tuple.TypeText, Name: "attname"},   // column name
		{Type: tuple.TypeInt32, Name: "atttypid"}, // the column's ColType
		{Type: tuple.TypeInt32, Name: "attnum"},   // column position, 1-based
	},
}
