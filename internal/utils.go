package internal

type ColType uint8

const (
	TypeInt32 ColType = iota + 1 // 1
	TypeInt64                    // 2
	TypeText                     // 3
	TypeBool                     // 4
)

type Column struct {
	Type ColType
	Name string
}

type TableMetaData struct {
	Name    string
	Columns []Column
}

func GetFlagFromLinePointer(lp []byte) {

}
