# catalog

This package holds the **system catalogs**: tables that describe the other tables. It also
holds **bootstrap**, which creates the catalogs the first time the engine starts (our
version of Postgres's `initdb`).

---

## Key ideas

**A catalog is an ordinary table.** It uses the same 8 KB pages, line pointers and
tuples as any user table. What makes it special is its rows: each row describes some
other table.

| Catalog | File | One row per… | Columns |
|---|---|---|---|
| `pg_class` | `base/1/1259` | table | `oid Int32`, `relname Text` |
| `pg_attribute` | `base/1/1249` | column of a table | `attrelid Int32`, `attname Text`, `atttypid Int32`, `attnum Int32` |

**OID = file name.** A table with OID 16384 is stored in `base/<dbOid>/16384`.

**OID ranges:**

| Range | Used for |
|---|---|
| `0` | invalid / "no object" |
| `1 – 16383` | system objects with fixed OIDs (`pg_class` = 1259, `pg_attribute` = 1249) |
| `16384+` | user tables (`FirstUserOid`). Stops user files from ever overwriting catalog files |

**The chicken-and-egg problem.** To read any table you look it up in `pg_class` and
`pg_attribute`. But those two are tables too, and they're described by their own rows.
That gives you a circle:

```
to read pg_class → need pg_class's columns → stored in pg_attribute
to read pg_attribute → need pg_attribute's columns → stored in pg_attribute
```

**How it's broken.** The engine already knows two things without looking anything up:

1. **Where the files are**: fixed OIDs (`PgClassOid`, `PgAttributeOid`), so their file
   paths are known.
2. **What their columns are**: hard-coded Go variables (`PgClassMeta`, `PgAttributeMeta`).

Bootstrap uses these two facts to **write** the first rows without ever **reading** a
catalog. After that, the catalogs contain rows describing themselves, and normal lookups
work.

---

## Files

| File | What it does |
|---|---|
| `bootstrap.go` | Constants, hard-coded catalog metadata, `Bootstrap()`, `Open()`, `RelationPath()` |
| `control.go` | Reads and writes `global/pg_control` |
| `rowcodec.go` | `encodeRow` / `decodeRow`: turns a row into bytes and back |
| `relfile.go` | `writeRelation`: packs rows into pages and writes a new relation file |
| `bootstrap_test.go` | Tests |

---

## What bootstrap creates on disk

```
<dataDir>/
├── global/                 cluster-wide files
│   └── pg_control          16 bytes: format version + OID counter
└── base/
    └── 1/                  database OID 1 (template1 in Postgres)
        ├── 1259            pg_class      — 1 page (8192 bytes)
        └── 1249            pg_attribute  — 1 page (8192 bytes)
```

**Rows in `pg_class` (1259):**

| oid | relname |
|---|---|
| 1259 | pg_class |
| 1249 | pg_attribute |

**Rows in `pg_attribute` (1249):** (`atttypid`: 1 = Int32, 3 = Text)

| attrelid | attname | atttypid | attnum |
|---|---|---|---|
| 1259 | oid | 1 | 1 |
| 1259 | relname | 3 | 2 |
| 1249 | attrelid | 1 | 1 |
| 1249 | attname | 3 | 2 |
| 1249 | atttypid | 1 | 3 |
| 1249 | attnum | 1 | 4 |

This is the self-description step. For example, the row `(1249, attname, Text, 2)` is
stored **inside** `pg_attribute` and says that pg_attribute's 2nd column is `attname`.

---

## How it works

### Startup: `Open(dataDir)`

```
Open(dataDir)
 │
 ├─ read global/pg_control
 │    ├─ OK            → return it (already bootstrapped)
 │    ├─ corrupt       → return ErrBadControlFile
 │    └─ missing       → Bootstrap(dataDir), then read it again
 │
 └─ Bootstrap refuses a non-empty dir without pg_control
    (that means an earlier bootstrap crashed halfway: delete the dir and retry)
```

### `Bootstrap(dataDir)`, in order

| Step | What happens | Why |
|---|---|---|
| 1 | Fail if `dataDir` is not empty | Never overwrite existing data |
| 2 | `mkdir global/` and `base/1/` | Directory layout |
| 3 | For each catalog: encode one `pg_class` row, plus one `pg_attribute` row per column, using the **hard-coded** metadata | The self-description step |
| 4 | `writeRelation` → `base/1/1259` and `base/1/1249` | Store the rows in pages |
| 5 | Write `pg_control` with `NextOid = 16384`, **last** | Its existence means "bootstrap finished". If there's a crash before this step, there's no pg_control and the next start refuses the half-built directory |

> Bootstrap never **reads** a catalog. If you change it, keep it that way.

---

## On-disk formats

### Row format (`rowcodec.go`)

```
[natts: uint16] [col 1] [col 2] ...        little-endian
  Int32 → 4 bytes   Int64 → 8 bytes   Bool → 1 byte   Text → uint32 length + bytes
```

Example: `(1259, "pg_class")` is 18 bytes:

```
02 00 | EB 04 00 00 | 08 00 00 00 | 70 67 5F 63 6C 61 73 73
natts   1259          len=8         "pg_class"
```

### How a catalog page looks (`base/1/1259`)

```
offset 0     ┌──────────────────────────────────────┐
             │ Header   Lower=32  Upper=8152        │ 24 B
offset 24    │ LP[0] → offset 8174, len 18          │  4 B
offset 28    │ LP[1] → offset 8152, len 22          │  4 B
offset 32    │ ........ free space ........         │
offset 8152  │ (1249, "pg_attribute")   22 B        │
offset 8174  │ (1259, "pg_class")       18 B        │
offset 8192  └──────────────────────────────────────┘
```

Tuples fill from the end of the page; line pointers fill from the start (see `internal/page`).

### `pg_control` (`control.go`)

16 bytes, little-endian. A fresh cluster looks like this:

```
offset  bytes          field     meaning
0       52 4F 54 53    magic     identifies the file as ours
4       01 00 00 00    version   on-disk format version (ControlVersion)
8       00 40 00 00    nextOid   next OID to hand out (16384)
12      0A 39 35 A9    crc       CRC-32 of bytes 0–11, detects corruption
```

- **Written atomically**: write `pg_control.tmp` → fsync → rename. A crash leaves either the
  old file or the new one, never a half-written mix.
- **Bump `ControlVersion`** whenever the page, row or catalog format changes, so old
  data directories are refused instead of being misread.

---

## References

- BKI, the Postgres bootstrap format: https://www.postgresql.org/docs/current/bki.html
- System catalog declarations: https://www.postgresql.org/docs/current/system-catalog-declarations.html
- `pg_class`: https://www.postgresql.org/docs/current/catalog-pg-class.html
- `pg_attribute`: https://www.postgresql.org/docs/current/catalog-pg-attribute.html
- Postgres's `pg_control` struct: `src/include/catalog/pg_control.h`
