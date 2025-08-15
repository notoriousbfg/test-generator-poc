package main

import (
	"github.com/notoriousbfg/test-generator/parse"
	"github.com/notoriousbfg/test-generator/render"
)

var (
	dir      = "./example"
	funcName = "SayHello"
)

func main() {
	f, err := parse.FindFunc(dir, funcName)
	if err != nil {
		panic(err)
	}
	test, err := parse.ReadFunc(f)
	if err != nil {
		panic(err)
	}
	err = render.Render(test)
	if err != nil {
		panic(err)
	}
}
