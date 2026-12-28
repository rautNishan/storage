package catalog

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"

	"github.com/rautNishan/storage/internal/tuple"
)

// Fixed OIDs. They are chosen at compile time, so the engine can find the
// catalog files (base/<db>/<oid>) WITHOUT looking anything up in a catalog.
// This is half of the answer to the chicken-and-egg problem.
const (
	PgClassOid     uint32 = 1259
	PgAttributeOid uint32 = 1249

	// OIDs below this are reserved for system objects; user tables start here.
	FirstUserOid uint32 = 16384

	// The database bootstrap writes into (template1 in Postgres).
	BootstrapDbOid uint32 = 1
)

// Hard-coded descriptions of the two core catalogs. This is the other half
// of the answer: the engine knows these layouts without reading any catalog,
// so it can encode the very first rows of pg_class and pg_attribute.
//
// Postgres equivalent: the structs in catalog/pg_class.h and pg_attribute.h,
// compiled into the binary.

// Do not add, remove, reorder or change the type of columns in PgClassMeta or
// PgAttributeMeta once a data directory has been bootstrapped. Rows on disk
// don't store column names or types, so DecodeRow relies on this exact order.
// A mismatch may return an error, or silently put values in the wrong columns
// when the types match (e.g. relname and relkind). To change the layout, also
// update the values in Bootstrap and re-create the data directory.
var PgClassMeta = tuple.TableMetaData{
	Name: "pg_class",
	Columns: []tuple.Column{
		{Type: tuple.TypeInt32, Name: "oid"},
		{Type: tuple.TypeText, Name: "relname"},
		{Type: tuple.TypeInt32, Name: "relfilenode"},
		{Type: tuple.TypeText, Name: "relkind"},
	},
}

var PgAttributeMeta = tuple.TableMetaData{
	Name: "pg_attribute",
	Columns: []tuple.Column{
		{Type: tuple.TypeInt32, Name: "attrelid"}, // OID of the table this column belongs to
		{Type: tuple.TypeText, Name: "attname"},   // column name
		{Type: tuple.TypeInt32, Name: "atttypid"}, // the column's ColType
		{Type: tuple.TypeInt32, Name: "attnum"},   // column position, 1-based
	},
}

// bootstrapCatalogs lists every catalog that bootstrap creates, in order.
var bootstrapCatalogs = []struct {
	Oid  uint32
	Meta tuple.TableMetaData
}{
	{PgClassOid, PgClassMeta},
	{PgAttributeOid, PgAttributeMeta},
}

// RelationPath returns the file that stores a relation: <dataDir>/base/<dbOid>/<relOid>.
func RelationPath(dataDir string, dbOid, relOid uint32) string {
	return filepath.Join(dataDir, "base", strconv.FormatUint(uint64(dbOid), 10), strconv.FormatUint(uint64(relOid), 10))
}

// Open is what runs on startup. If the data directory is already
// initialized, it loads pg_control. If the directory is empty or missing, it
// runs Bootstrap first. A directory that is non-empty but has no pg_control is
// a half-finished bootstrap, and Bootstrap refuses it.
func Open(dataDir string) (ControlFile, error) {
	cf, err := readControlFile(dataDir)
	if err == nil {
		return cf, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return ControlFile{}, err
	}
	if err := Bootstrap(dataDir); err != nil {
		return ControlFile{}, err
	}
	return readControlFile(dataDir)
}

// Bootstrap is this engine's initdb. It creates pg_class and pg_attribute and
// fills them with rows that describe themselves.
//
// Note what it never does: read a catalog. Every file path comes from a fixed
// OID and every row layout comes from the hard-coded *Meta variables.
func Bootstrap(dataDir string) error {
	// Like initdb, refuse any directory that already has something in it.
	entries, err := os.ReadDir(dataDir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if len(entries) > 0 {
		return fmt.Errorf("bootstrap: data directory %q is not empty but has no %s; remove it and retry", dataDir, controlFileName)
	}

	// a) Directory layout.
	//    global/  → cluster-wide files (pg_control; pg_database later)
	//    base/1/  → the bootstrap database
	if err := os.MkdirAll(filepath.Join(dataDir, "global"), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(dataDir, "base", strconv.FormatUint(uint64(BootstrapDbOid), 10)), 0o755); err != nil {
		return err
	}

	// c) Build the self-describing rows, encoding them with the hard-coded metadata.
	var classRows, attrRows [][]byte
	for _, c := range bootstrapCatalogs {
		// One pg_class row per catalog: (oid, relname).
		row, err := tuple.EncodeRow(PgClassMeta, []any{int32(c.Oid), c.Meta.Name, int32(c.Oid), "r"})
		if err != nil {
			return fmt.Errorf("bootstrap: pg_class row for %s: %w", c.Meta.Name, err)
		}
		classRows = append(classRows, row)

		// One pg_attribute row per column: (attrelid, attname, atttypid, attnum).
		for i, col := range c.Meta.Columns {
			row, err := tuple.EncodeRow(PgAttributeMeta, []any{int32(c.Oid), col.Name, int32(col.Type), int32(i + 1)})
			if err != nil {
				return fmt.Errorf("bootstrap: pg_attribute row for %s.%s: %w", c.Meta.Name, col.Name, err)
			}
			attrRows = append(attrRows, row)
		}
	}

	// b) + c) Create the relation files and write the rows into them.
	if err := writeRelation(RelationPath(dataDir, BootstrapDbOid, PgClassOid), classRows); err != nil {
		return fmt.Errorf("bootstrap: pg_class: %w", err)
	}
	if err := writeRelation(RelationPath(dataDir, BootstrapDbOid, PgAttributeOid), attrRows); err != nil {
		return fmt.Errorf("bootstrap: pg_attribute: %w", err)
	}

	// d) LAST: pg_control. Its presence marks bootstrap as complete, and it
	//    stores the OID counter so user tables start at FirstUserOid.
	return writeControlFile(dataDir, ControlFile{Version: ControlVersion, NextOid: FirstUserOid})
}
