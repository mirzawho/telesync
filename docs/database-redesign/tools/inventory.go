//go:build ignore

// Index direct SQL and transaction call sites. Run from the repository root.
package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func main() {
	out := csv.NewWriter(os.Stdout)
	out.Comma = '\t'
	write := func(row ...string) {
		if err := out.Write(row); err != nil {
			log.Fatal(err)
		}
	}
	write("ID", "Source", "Function", "Receiver", "Method", "Lexically in loop", "SQL or source expression")
	n := 0
	fset := token.NewFileSet()
	for _, root := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			f, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				return err
			}
			expr := func(node ast.Expr) string {
				var buf bytes.Buffer
				if err := format.Node(&buf, fset, node); err != nil {
					log.Fatal(err)
				}
				return strings.Join(strings.Fields(buf.String()), " ")
			}
			for _, decl := range f.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Body == nil {
					continue
				}
				var stack []ast.Node
				ast.Inspect(fn.Body, func(node ast.Node) bool {
					if node == nil {
						stack = stack[:len(stack)-1]
						return false
					}
					stack = append(stack, node)
					call, ok := node.(*ast.CallExpr)
					if !ok {
						return true
					}
					sel, ok := call.Fun.(*ast.SelectorExpr)
					if !ok {
						return true
					}
					var stmt string
					switch sel.Sel.Name {
					case "ExecContext", "QueryContext", "QueryRowContext", "PrepareContext":
						if len(call.Args) < 2 {
							return true
						}
						stmt = expr(call.Args[1])
					case "Exec", "Query", "QueryRow", "Prepare":
						if len(call.Args) == 0 {
							return true
						}
						stmt = expr(call.Args[0])
					case "Begin", "BeginTx", "Commit", "Rollback":
					default:
						return true
					}
					inLoop := false
					for _, ancestor := range stack {
						switch ancestor.(type) {
						case *ast.RangeStmt, *ast.ForStmt:
							inLoop = true
						}
					}
					n++
					write(fmt.Sprintf("Q-%03d", n), fset.Position(sel.Pos()).String(), fn.Name.Name, expr(sel.X), sel.Sel.Name, strconv.FormatBool(inLoop), stmt)
					return true
				})
			}
			return nil
		})
		if err != nil {
			log.Fatal(err)
		}
	}
	out.Flush()
	if err := out.Error(); err != nil {
		log.Fatal(err)
	}
}
