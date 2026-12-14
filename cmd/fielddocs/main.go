// Command fielddocs writes the file that maps each query struct field to its
// doc comment, so bikegeo <command> --help can print a field's documentation
// without a second copy of it. It reads the Go sources of one package with
// go/parser and go/doc, and writes fielddocs_gen.go beside them.
//
// Run it through go generate. With -check it writes nothing and fails when the
// committed file differs from what the sources now produce.
//
// The map keys are "Struct" for a struct's own doc comment and
// "Struct.field" for a field, where field is its json name, the name a query
// document gives it. A field's doc comment starts with its Go name by
// convention; the generated text starts with the json name instead.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/doc"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// outputFile is the generated file's name in the package directory.
const outputFile = "fielddocs_gen.go"

func main() {
	check := flag.Bool("check", false, "fail when the generated file is stale instead of writing it")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: fielddocs [-check] [package directory]")
		flag.PrintDefaults()
	}
	flag.Parse()
	dir := "."
	switch flag.NArg() {
	case 0:
	case 1:
		dir = flag.Arg(0)
	default:
		flag.Usage()
		os.Exit(2)
	}
	if err := run(dir, *check); err != nil {
		fmt.Fprintln(os.Stderr, "fielddocs:", err)
		os.Exit(1)
	}
}

func run(dir string, check bool) error {
	if check {
		return checkFresh(dir)
	}
	generated, err := generate(dir)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, outputFile), generated, 0o644)
}

// errStale reports a generated file that differs from its sources.
var errStale = errors.New("generated file is stale; run go generate in the package")

// checkFresh fails when the committed file in dir differs from the one the
// package's sources now generate.
func checkFresh(dir string) error {
	want, err := generate(dir)
	if err != nil {
		return err
	}
	have, err := os.ReadFile(filepath.Join(dir, outputFile))
	if err != nil {
		return fmt.Errorf("%w: %v", errStale, err)
	}
	if !bytes.Equal(have, want) {
		return fmt.Errorf("%s: %w", filepath.Join(dir, outputFile), errStale)
	}
	return nil
}

// generate returns the generated file for the package in dir.
func generate(dir string) ([]byte, error) {
	fset := token.NewFileSet()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []*ast.File
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || name == outputFile {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		files = append(files, file)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no Go files in %s", dir)
	}
	pkg, err := doc.NewFromFiles(fset, files, "", doc.AllDecls)
	if err != nil {
		return nil, err
	}

	docs := map[string]string{}
	for _, typ := range pkg.Types {
		for _, spec := range typ.Decl.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok || typeSpec.Name.Name != typ.Name {
				continue
			}
			structType, ok := typeSpec.Type.(*ast.StructType)
			if !ok {
				continue
			}
			addStruct(docs, pkg, typ, structType)
		}
	}
	return render(pkg.Name, docs)
}

// addStruct records the doc comment of typ and of each of its fields that a
// document names with a json tag. A struct with no such field is no query
// type and is left out.
func addStruct(docs map[string]string, pkg *doc.Package, typ *doc.Type, structType *ast.StructType) {
	documented := false
	for _, field := range structType.Fields.List {
		name := jsonName(field)
		if name == "" {
			continue
		}
		docs[typ.Name+"."+name] = documentName(text(pkg, field.Doc.Text()), field.Names[0].Name, name)
		documented = true
	}
	if documented {
		docs[typ.Name] = text(pkg, typ.Doc)
	}
}

// documentName replaces the Go field name a doc comment starts with by the
// name a document gives the field, which is the name its reader knows.
func documentName(doc, goName, name string) string {
	if rest, ok := strings.CutPrefix(doc, goName+" "); ok {
		return name + " " + rest
	}
	return doc
}

// jsonName returns the field's json name, or "" when it has none.
func jsonName(field *ast.Field) string {
	if field.Tag == nil || len(field.Names) != 1 {
		return ""
	}
	tag, err := strconv.Unquote(field.Tag.Value)
	if err != nil {
		return ""
	}
	name, _, _ := strings.Cut(reflect.StructTag(tag).Get("json"), ",")
	if name == "-" {
		return ""
	}
	return name
}

// text formats a doc comment as plain text, keeping its lists.
func text(pkg *doc.Package, comment string) string {
	return strings.TrimSpace(string(pkg.Text(comment)))
}

func render(pkgName string, docs map[string]string) ([]byte, error) {
	var out bytes.Buffer
	out.WriteString("// Code generated by cmd/fielddocs; DO NOT EDIT.\n\n")
	out.WriteString("// The doc comment of every struct and document field in the package, for\n")
	out.WriteString("// bikegeo <command> --help.\n\n")
	fmt.Fprintf(&out, "package %s\n\n", pkgName)
	out.WriteString("// fieldDocs maps \"Struct\" and \"Struct.field\" to a doc comment.\n")
	out.WriteString("var fieldDocs = map[string]string{\n")
	keys := make([]string, 0, len(docs))
	for key := range docs {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	for _, key := range keys {
		fmt.Fprintf(&out, "\t%s: %s,\n", strconv.Quote(key), strconv.Quote(docs[key]))
	}
	out.WriteString("}\n")
	return format.Source(out.Bytes())
}
