package catalog

// https://www.postgresql.org/docs/current/catalog-pg-class.html
type TableMetaData struct {
	Name    string
	Columns []Column
}
