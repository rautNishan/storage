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
}
