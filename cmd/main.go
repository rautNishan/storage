package main

import (
	"fmt"

	"github.com/rautNishan/storage"
)

func main() {
	fmt.Println("This is storage")
	// data := ([]byte("1 Nishan"))
	page := storage.GetNewPage()

	// fmt.Printf("Size of pointer: %d\n", unsafe.Sizeof(page))
	// fmt.Printf("Size of Page:    %d\n", unsafe.Sizeof(*page))
	// page.AddTuple(data)
	page.GetTuple(0)
}
