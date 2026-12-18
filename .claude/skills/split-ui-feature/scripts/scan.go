//go:build ignore

// Usage: go run .claude/skills/split-ui-feature/scripts/scan.go cmd/opendocs file.go [file.go ...]
// Lists, for the given files, each function that takes ui and the ui fields and methods it uses, then the
// functions elsewhere that call a method or function defined in those files. Names are matched, not types, and names of two letters or fewer are ignored.
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type fn struct {
	file, name      string
	fields, methods []string
	calls           map[string]bool
}

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: scan.go DIR FILE...")
		os.Exit(2)
	}
	dir, feature := os.Args[1], map[string]bool{}
	for _, f := range os.Args[2:] {
		feature[f] = true
	}
	fset := token.NewFileSet()
	paths, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	var files []*ast.File
	for _, p := range paths {
		a, err := parser.ParseFile(fset, p, nil, 0)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		files = append(files, a)
	}
	fields, methods := map[string]bool{}, map[string]bool{}
	for _, a := range files {
		for _, d := range a.Decls {
			switch d := d.(type) {
			case *ast.GenDecl:
				for _, s := range d.Specs {
					ts, ok := s.(*ast.TypeSpec)
					st, isStruct := ast.Expr(nil), false
					if ok {
						st, isStruct = ts.Type, true
					}
					if !isStruct {
						continue
					}
					if t, ok := st.(*ast.StructType); ok && (ts.Name.Name == "ui" || strings.HasSuffix(ts.Name.Name, "Holder")) {
						for _, f := range t.Fields.List {
							for _, n := range f.Names {
								fields[n.Name] = true
							}
						}
					}
				}
			case *ast.FuncDecl:
				if d.Recv != nil && isUI(d.Recv.List[0].Type) {
					methods[d.Name.Name] = true
				}
			}
		}
	}
	var all []fn
	defined := map[string]bool{}
	for _, a := range files {
		file := filepath.Base(fset.Position(a.Pos()).Filename)
		for _, d := range a.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			if feature[file] {
				defined[fd.Name.Name] = true
			}
			var params []string
			if fd.Recv != nil && isUI(fd.Recv.List[0].Type) && len(fd.Recv.List[0].Names) > 0 {
				params = append(params, fd.Recv.List[0].Names[0].Name)
			}
			for _, p := range fd.Type.Params.List {
				if isUI(p.Type) {
					for _, n := range p.Names {
						params = append(params, n.Name)
					}
				}
			}
			if fd.Name.Name == "main" {
				params = append(params, "u")
			}
			f, m, calls := map[string]bool{}, map[string]bool{}, map[string]bool{}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.SelectorExpr:
					if id, ok := n.X.(*ast.Ident); ok {
						for _, p := range params {
							if id.Name == p {
								if methods[n.Sel.Name] {
									m[n.Sel.Name] = true
								} else if fields[n.Sel.Name] {
									f[n.Sel.Name] = true
								}
							}
						}
					}
					calls[n.Sel.Name] = true
				case *ast.CallExpr:
					if id, ok := n.Fun.(*ast.Ident); ok {
						calls[id.Name] = true
					}
				}
				return true
			})
			if len(params) > 0 || feature[file] {
				all = append(all, fn{file, fd.Name.Name, keys(f), keys(m), calls})
			}
		}
	}
	fmt.Println("== functions in the feature files that take ui")
	for _, x := range all {
		if feature[x.file] && (len(x.fields) > 0 || len(x.methods) > 0) {
			fmt.Printf("%s %s: fields=%v methods=%v\n", x.file, x.name, x.fields, x.methods)
		}
	}
	fmt.Println("== functions elsewhere that call something defined in the feature files")
	for _, x := range all {
		if feature[x.file] {
			continue
		}
		var hit []string
		for name := range defined {
			if len(name) > 2 && x.calls[name] {
				hit = append(hit, name)
			}
		}
		sort.Strings(hit)
		if len(hit) > 0 {
			fmt.Printf("%s %s -> %v\n", x.file, x.name, hit)
		}
	}
	fmt.Println("== ui fields used by functions elsewhere (to see what stays shared)")
	used := map[string]map[string]bool{}
	for _, x := range all {
		if feature[x.file] {
			continue
		}
		for _, f := range x.fields {
			if used[f] == nil {
				used[f] = map[string]bool{}
			}
			used[f][x.file] = true
		}
	}
	var names []string
	for f := range used {
		names = append(names, f)
	}
	sort.Strings(names)
	for _, f := range names {
		fmt.Printf("%s: %v\n", f, keys(used[f]))
	}
}

func isUI(e ast.Expr) bool {
	if s, ok := e.(*ast.StarExpr); ok {
		e = s.X
	}
	id, ok := e.(*ast.Ident)
	return ok && id.Name == "ui"
}

func keys(m map[string]bool) []string {
	var r []string
	for k := range m {
		r = append(r, k)
	}
	sort.Strings(r)
	return r
}
