package render

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/dave/jennifer/jen"
	"github.com/notoriousbfg/test-generator/models"
)

func Render(test *models.Test) error {
	filePath := strings.TrimSuffix(test.FileName, ".go")
	packageName := strings.TrimSuffix(filepath.Base(test.FileName), ".go")
	f := jen.NewFilePathName(filePath, packageName)

	functionArgs := []jen.Code{}
	for _, arg := range test.Args {
		functionArgs = append(functionArgs, jen.Id(arg.Name).Id(arg.Type))
	}

	var hasCtx bool
	callArgs := []jen.Code{}
	for _, arg := range test.Args {
		if arg.Type == "context.Context" {
			callArgs = append(callArgs, jen.Id("ctx"))
			hasCtx = true
		} else {
			callArgs = append(callArgs,
				jen.Id("tt").Dot("args").Dot(arg.Name),
			)
		}
	}

	f.Func().
		Id(fmt.Sprintf("Test_%s", test.FuncName)).
		Params(jen.Id("t").Op("*").Qual("testing", "T")).
		Block(
			// type args {...}
			jen.Type().Id("args").Struct(functionArgs...),
			// type testCase {...}
			jen.Type().Id("testCase").Struct(
				jen.Id("name").String(),
				jen.Id("args").Id("args"),
				jen.Id("want").String(),
				jen.Id("wantErr").Bool(),
			),
			// tests := []testCase{}
			jen.Id("tests").Op(":=").Index().Id("testCase").Values(),
			// for _, tt := range tests { t.Run(tt.name, func(t *testing.T) { ... }) }
			jen.For(jen.List(jen.Id("_"), jen.Id("tt")).Op(":=").Range().Id("tests")).Block(
				jen.Id("t").Dot("Run").Call(
					jen.Id("tt").Dot("name"),
					jen.Func().Params(jen.Id("t").Op("*").Qual("testing", "T")).Block(
						func() jen.Code {
							if hasCtx {
								return jen.Id("ctx").Op(":=").Qual("context", "Background").Call()
							}
							return nil
						}(),

						// got, err := test.FuncName(tt.args.name)
						jen.List(jen.Id("got"), jen.Id("err")).Op(":=").Id(test.FuncName).Call(callArgs...),

						// if (err != nil) != tt.wantErr { t.Fatalf(...) }
						jen.If(
							jen.Parens(jen.Id("err").Op("!=").Nil()).Op("!=").Id("tt").Dot("wantErr"),
						).Block(
							jen.Id("t").Dot("Fatalf").Call(
								jen.Lit(test.FuncName+"() error = %v, wantErr %v"),
								jen.Id("err"),
								jen.Id("tt").Dot("wantErr"),
							),
						),

						// if got != tt.want { t.Errorf(...) }
						jen.If(jen.Id("got").Op("!=").Id("tt").Dot("want")).Block(
							jen.Id("t").Dot("Errorf").Call(
								jen.Lit(test.FuncName+"() = %v, want %v"),
								jen.Id("got"),
								jen.Id("tt").Dot("want"),
							),
						),
					),
				),
			),
		)

	// TODO: if file exists, append
	return f.Save(fmt.Sprintf("%s_test.go", filePath))
}
