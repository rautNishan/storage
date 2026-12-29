package main

import (
	"fmt"
	"log"

	"github.com/rautNishan/storage/internal/catalog"
)

func main() {
	cf, err := catalog.Open("data")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("ready: version=%d nextOid=%d\n", cf.Version, cf.NextOid)
	// pgClassRows, _ := catalog.ReadPGClass(catalog.RelationPath("data", uint32(1), uint32(1259)))
	// fmt.Printf("These are rows: %v\n", pgClassRows)
	pgAttributeRows, _ := catalog.ReadPGAttribute(catalog.RelationPath("data", uint32(1), uint32(1249)))
	fmt.Printf("These are attribute rows: %v\n", pgAttributeRows)
	fmt.Printf("")
}
