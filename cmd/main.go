package main

import "github.com/rautNishan/storage"

func main() {
	// fmt.Println("This is storage")
	// data := ([]byte("1 Nishan"))
	// page := storage.GetNewPage()

	// fmt.Printf("Size of pointer: %d\n", unsafe.Sizeof(page))
	// fmt.Printf("Size of Page:    %d\n", unsafe.Sizeof(*page))
	// page.AddTuple(data)
	// page.GetTuple(0)
	// fmt.Printf("This is the number of page contains in single file: %d\n", storage.PageContainsInASingleFile)
	// t := storage.Table{}
	// t.GetPage(2)
	storage.CreateNewTable(storage.TableMetaData{
		Name: "Hero",
		Columns: []storage.Column{
			{Type: storage.TypeInt32, Name: "Id"},
			{Type: storage.TypeText, Name: "Name"},
		},
	})
}
