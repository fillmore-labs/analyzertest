package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"strconv"

	"golang.org/x/tools/go/analysis"
)

var Analyzer = &analysis.Analyzer{
	Name: "analyzer",
	Doc:  "analyzer demonstrates the suggested fixes ordering difference between singlechecker and analysistest",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			gendecl, ok := decl.(*ast.GenDecl)
			if !ok || gendecl.Tok != token.CONST {
				continue
			}
			// A const declaration's specs are always *ast.ValueSpec.
			for _, spec := range gendecl.Specs {
				for _, id := range spec.(*ast.ValueSpec).Names {
					// We intentionally use decl.Pos() (the start of the const block).
					// This forces all fixes for a given block to target the same positon.
					pass.Report(diagnostic(id, gendecl.Pos()))
				}
			}
		}
	}

	return nil, nil
}

func diagnostic(id *ast.Ident, pos token.Pos) analysis.Diagnostic {
	return analysis.Diagnostic{
		Pos:     id.Pos(),
		End:     id.End(),
		Message: "Constant " + strconv.Quote(id.Name),
		SuggestedFixes: []analysis.SuggestedFix{{
			Message: "Comment " + strconv.Quote(id.Name),
			TextEdits: []analysis.TextEdit{{
				Pos:     pos,
				End:     pos,
				NewText: fmt.Appendf(nil, "// %s is a constant.\n", id.Name),
			}},
		}},
	}
}
