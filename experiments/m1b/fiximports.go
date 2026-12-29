// fiximports reads a Go file on standard input, removes unused imports, adds
// missing ones from a fixed list of standard packages, and prints the result.
// Input that cannot be parsed is printed unchanged. Part of the M1b experiment.
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path"
	"sort"
	"strconv"
	"strings"
)

var known = map[string]string{}

func init() {
	for _, p := range strings.Fields(`bytes cmp context encoding/json errors fmt io log maps math net/http net/url
		regexp slices sort strconv strings sync time unicode unicode/utf8`) {
		known[path.Base(p)] = p
	}
}

func main() {
	src, err := io.ReadAll(os.Stdin)
	if err != nil {
		os.Exit(1)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, parser.ParseComments)
	if err != nil {
		os.Stdout.Write(src)
		return
	}
	unresolved := map[*ast.Ident]bool{}
	for _, id := range f.Unresolved {
		unresolved[id] = true
	}
	used := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok && unresolved[id] {
				used[id.Name] = true
			}
		}
		return true
	})
	lines := map[string]bool{}
	for _, im := range f.Imports {
		p, _ := strconv.Unquote(im.Path.Value)
		name, prefix := path.Base(p), ""
		if im.Name != nil {
			name, prefix = im.Name.Name, im.Name.Name+" "
		}
		if used[name] || name == "_" || name == "." {
			lines[prefix+im.Path.Value] = true
			delete(used, name)
		}
	}
	for name := range used {
		if p, ok := known[name]; ok {
			lines[strconv.Quote(p)] = true
		}
	}
	// Cut the old import declarations and write one new block after the package line.
	off := func(p token.Pos) int { return fset.Position(p).Offset }
	at := off(f.Name.End())
	body, last := "", at
	for _, d := range f.Decls {
		if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.IMPORT {
			body += string(src[last:off(g.Pos())])
			last = off(g.End())
		}
	}
	body += string(src[last:])
	var out []string
	for l := range lines {
		out = append(out, "\t"+l+"\n")
	}
	sort.Strings(out)
	fmt.Print(string(src[:at]))
	if len(out) > 0 {
		fmt.Print("\n\nimport (\n" + strings.Join(out, "") + ")\n")
	}
	fmt.Print(body)
}
