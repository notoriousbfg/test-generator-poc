package parse

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/notoriousbfg/test-generator/models"
)

type FoundFunc struct {
	Decl *ast.FuncDecl
	Pos  token.Position
}

func FindFunc(dir, funcName string) (*FoundFunc, error) {
	var foundFunc *FoundFunc
	fset := token.NewFileSet()
	if err := filepath.Walk(dir, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			return err
		}
		for _, decl := range file.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			if fd.Name.Name != funcName {
				continue
			}
			foundFunc = &FoundFunc{
				Decl: fd,
				Pos:  fset.Position(fd.Pos()),
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return foundFunc, nil
}

func ReadFunc(f *FoundFunc) (*models.Test, error) {
	args := make([]models.FunctionArgument, 0)
	for _, field := range f.Decl.Type.Params.List {
		var typeBuf bytes.Buffer
		_ = printer.Fprint(&typeBuf, token.NewFileSet(), field.Type)

		for _, name := range field.Names {
			args = append(args, models.FunctionArgument{
				Name: name.Name,
				Type: typeBuf.String(),
			})
		}
	}
	test := &models.Test{
		FileName: f.Pos.Filename,
		FuncName: f.Decl.Name.Name,
		Args:     args,
	}

	return test, nil
}
