package main

import (
	"fmt"
	"log"
	"sort"

	"github.com/rautNishan/storage/internal/catalog"
	"github.com/rautNishan/storage/internal/table"
)

func main() {
	cf, err := catalog.Open("data")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("ready: version=%d nextOid=%d\n", cf.Version, cf.NextOid)

	// pgClassRows, err := catalog.ReadPGClass(catalog.RelationPath("data", catalog.BootstrapDbOid, catalog.PgClassOid))
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// pgAttributeRows, err := catalog.ReadPGAttribute(catalog.RelationPath("data", catalog.BootstrapDbOid, catalog.PgAttributeOid))
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// printTable("pg_class", columnNames(pgAttributeRows, internal.PgClassOid), pgClassRows)
	// printTable("pg_attribute", columnNames(pgAttributeRows, internal.PgAttributeOid), pgAttributeRows)
	t, err := table.GetTable("pg_class")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("This is t: %v\n", t)
}

func columnNames(pgAttributeRows [][]any, tableOid uint32) []string {
	var cols [][]any
	for _, attr := range pgAttributeRows {
		if attr[0].(int32) == int32(tableOid) {
			cols = append(cols, attr)
		}
	}
	sort.Slice(cols, func(i, j int) bool {
		return cols[i][3].(int32) < cols[j][3].(int32)
	})

	names := make([]string, len(cols))
	for i, col := range cols {
		names[i] = col[1].(string)
	}
	return names
}

// printTable prints the column names once, then the values of every row.
func printTable(name string, columns []string, rows [][]any) {
	fmt.Printf("\n%s\n%v\n", name, columns)
	for _, row := range rows {
		fmt.Println(row)
	}
}
