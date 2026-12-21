package catalog

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"

	"github.com/rautNishan/storage/internal"
	"github.com/rautNishan/storage/internal/page"
)

// readRelationRows reads every tuple of a relation file, page by page and slot
// by slot, and decodes it with meta. It decodes line pointers itself because
// page.GetTuple isn't finished yet; switch to GetTuple once it is.
func readRelationRows(t *testing.T, path string, meta internal.TableMetaData) [][]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if len(data)%page.PageSize != 0 {
		t.Fatalf("%s: size %d is not a multiple of the page size", path, len(data))
	}

	var rows [][]any
	for off := 0; off < len(data); off += page.PageSize {
		p := page.GetNewPage()
		copy(p.Bytes(), data[off:off+page.PageSize])

		nslots := (int(p.Header.Lower) - page.HeaderSize) / page.LinePointerSize
		for slot := range nslots {
			lp := binary.LittleEndian.Uint32(p.Data[slot*page.LinePointerSize:])
			offset, length := int(lp&0x7FFF), int(lp>>17)
			tuple := p.Data[offset-page.HeaderSize : offset-page.HeaderSize+length]

			row, err := decodeRow(meta, tuple)
			if err != nil {
				t.Fatalf("%s page %d slot %d: %v", path, off/page.PageSize, slot, err)
			}
			rows = append(rows, row)
		}
	}
	return rows
}

func TestBootstrap_CreatesLayoutAndControlFile(t *testing.T) {
	dir := t.TempDir()
	if err := Bootstrap(dir); err != nil {
		t.Fatalf("Bootstrap: %v", err)
	}

	for _, p := range []string{
		RelationPath(dir, BootstrapDbOid, PgClassOid),     // base/1/1259
		RelationPath(dir, BootstrapDbOid, PgAttributeOid), // base/1/1249
		filepath.Join(dir, "global", "pg_control"),
	} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("expected %s to exist: %v", p, err)
		}
	}

	cf, err := readControlFile(dir)
	if err != nil {
		t.Fatalf("readControlFile: %v", err)
	}
	if cf != (ControlFile{Version: ControlVersion, NextOid: FirstUserOid}) {
		t.Errorf("control file = %+v, want NextOid %d", cf, FirstUserOid)
	}
}

// The "done when" check: pg_class holds exactly the rows describing the catalogs.
func TestBootstrap_PgClassDescribesCatalogs(t *testing.T) {
	dir := t.TempDir()
	if err := Bootstrap(dir); err != nil {
		t.Fatalf("Bootstrap: %v", err)
	}

	got := readRelationRows(t, RelationPath(dir, BootstrapDbOid, PgClassOid), PgClassMeta)
	want := [][]any{
		{int32(1259), "pg_class", int32(1259), "t"},
		{int32(1249), "pg_attribute", int32(1249), "t"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("pg_class rows = %v, want %v", got, want)
	}
}

// Rebuild each catalog's metadata from the rows on disk, the same way
// GetTable will later. It must equal the hard-coded metadata.
func TestBootstrap_PgAttributeRebuildsCatalogMeta(t *testing.T) {
	dir := t.TempDir()
	if err := Bootstrap(dir); err != nil {
		t.Fatalf("Bootstrap: %v", err)
	}

	classRows := readRelationRows(t, RelationPath(dir, BootstrapDbOid, PgClassOid), PgClassMeta)
	attrRows := readRelationRows(t, RelationPath(dir, BootstrapDbOid, PgAttributeOid), PgAttributeMeta)

	for _, c := range bootstrapCatalogs {
		// Find the name in pg_class.
		var name string
		for _, r := range classRows {
			if r[0].(int32) == int32(c.Oid) {
				name = r[1].(string)
			}
		}

		// Collect its columns from pg_attribute, ordered by attnum.
		var cols []internal.Column
		var nums []int32
		for _, r := range attrRows {
			if r[0].(int32) == int32(c.Oid) {
				cols = append(cols, internal.Column{Name: r[1].(string), Type: internal.ColType(r[2].(int32))})
				nums = append(nums, r[3].(int32))
			}
		}
		sort.Sort(byAttnum{cols, nums})

		got := internal.TableMetaData{Name: name, Columns: cols}
		if !reflect.DeepEqual(got, c.Meta) {
			t.Errorf("rebuilt metadata for oid %d = %+v, want %+v", c.Oid, got, c.Meta)
		}
	}
}

type byAttnum struct {
	cols []internal.Column
	nums []int32
}

func (b byAttnum) Len() int           { return len(b.cols) }
func (b byAttnum) Less(i, j int) bool { return b.nums[i] < b.nums[j] }
func (b byAttnum) Swap(i, j int) {
	b.cols[i], b.cols[j] = b.cols[j], b.cols[i]
	b.nums[i], b.nums[j] = b.nums[j], b.nums[i]
}

func TestOpen_BootstrapsOnlyOnce(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data") // does not exist yet

	cf, err := Open(dir)
	if err != nil {
		t.Fatalf("first Open: %v", err)
	}
	if cf.NextOid != FirstUserOid {
		t.Fatalf("NextOid = %d, want %d", cf.NextOid, FirstUserOid)
	}

	// Pretend some tables were created, then "restart".
	if err := writeControlFile(dir, ControlFile{Version: ControlVersion, NextOid: 16390}); err != nil {
		t.Fatal(err)
	}
	cf, err = Open(dir)
	if err != nil {
		t.Fatalf("second Open: %v", err)
	}
	if cf.NextOid != 16390 {
		t.Errorf("NextOid after restart = %d, want 16390 (bootstrap must not run again)", cf.NextOid)
	}
}

func TestOpen_RefusesHalfInitializedDir(t *testing.T) {
	dir := t.TempDir()
	// Simulate a crash mid-bootstrap: catalog dir exists, pg_control doesn't.
	if err := os.MkdirAll(filepath.Join(dir, "base", "1"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(dir); err == nil {
		t.Fatal("Open on a half-initialized directory should fail")
	}
}

func TestOpen_RejectsCorruptControlFile(t *testing.T) {
	dir := t.TempDir()
	if err := Bootstrap(dir); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "global", "pg_control")
	data, _ := os.ReadFile(path)
	data[8] ^= 0xFF // flip bits in nextOid; CRC no longer matches
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(dir); !errors.Is(err, ErrBadControlFile) {
		t.Fatalf("err = %v, want ErrBadControlFile", err)
	}
}

func TestRowCodec_RoundTrip(t *testing.T) {
	meta := internal.TableMetaData{Name: "t", Columns: []internal.Column{
		{Type: internal.TypeInt32, Name: "a"},
		{Type: internal.TypeInt64, Name: "b"},
		{Type: internal.TypeBool, Name: "c"},
		{Type: internal.TypeText, Name: "d"},
		{Type: internal.TypeText, Name: "e"},
	}}
	in := []any{int32(-7), int64(1 << 40), true, "Nishan", ""}

	data, err := encodeRow(meta, in)
	if err != nil {
		t.Fatalf("encodeRow: %v", err)
	}
	out, err := decodeRow(meta, data)
	if err != nil {
		t.Fatalf("decodeRow: %v", err)
	}
	if !reflect.DeepEqual(in, out) {
		t.Errorf("round trip = %v, want %v", out, in)
	}

	if _, err := decodeRow(meta, data[:len(data)-1]); !errors.Is(err, ErrBadRow) {
		t.Errorf("truncated row: err = %v, want ErrBadRow", err)
	}
	if _, err := encodeRow(meta, []any{"wrong", int64(1), true, "x", "y"}); !errors.Is(err, ErrBadRow) {
		t.Errorf("wrong type: err = %v, want ErrBadRow", err)
	}
}
