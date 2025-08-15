package models

type FunctionArgument struct {
	Name string
	Type string
}

type Test struct {
	FileName     string
	FuncName     string
	ReceiverName string
	FieldNames   []string
	Args         []FunctionArgument
}
