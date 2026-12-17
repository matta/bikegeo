// Package layering_test checks the import layering of the module's packages and
// the placement of their package comments.
//
// Each package has a layer, and production code may import only packages in
// lower layers. Domain packages below catalog never import it: callers pass
// catalog data in, so those packages unit-test with small fixtures.
//
// The pure calculation core also imports only an allowlist of standard
// packages: no I/O, network, or OS access. A core that is pure computation can
// be ported, for example to Rust, against the CLI JSON and invariant tests as
// its oracle.
package layering_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	pathpkg "path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

const modulePath = "github.com/matta/bikegeo/"

// layers assigns every package in the module a layer. A new package must be
// added here, which forces a decision about where it sits.
var layers = map[string]int{
	"internal/partdata":      3,
	"data":                   0,
	"internal/datafile":      1,
	"internal/document":      1,
	"internal/pose":          0,
	"internal/cliout":        0,
	"internal/clause":        0,
	"internal/clausetest":    1, // the literal reference that tests check clause against
	"internal/condition":     1,
	"internal/bounds":        1,
	"internal/survey":        1,
	"internal/parts":         2,
	"internal/assembly":      3,
	"internal/fit":           4,
	"internal/measurements":  4,
	"internal/catalog":       5,
	"internal/compare":       5,
	"internal/query":         6,
	"internal/querytest":     7, // completes queries for tests
	"internal/survey/fenrir": 6,
	"internal/diagram":       7,
	"cmd/bikegeo":            8,
	"cmd/geosolve":           8,
	"cmd/fielddocs":          8,
	"cmd/narrowing":          8,
}

// TestImportLayering fails when a package imports one in its own or a higher
// layer, or when a package has no layer.
func TestImportLayering(t *testing.T) {
	imports := mustProductionImports(t)
	for pkg := range layers {
		if _, ok := imports[pkg]; !ok {
			t.Errorf("layer listed for %s, which has no production Go files", pkg)
		}
	}
	for pkg, deps := range imports {
		layer, ok := layers[pkg]
		if !ok {
			t.Errorf("package %s has no layer; add it to layers", pkg)
			continue
		}
		for dep := range deps {
			depLayer, ok := layers[dep]
			if !ok {
				continue // a standard package, or one reported on its own
			}
			if depLayer >= layer {
				t.Errorf("%s (layer %d) imports %s (layer %d); imports must go to a lower layer", pkg, layer, dep, depLayer)
			}
		}
	}
}

// generalPackages know nothing about bikes: callers describe their own data to
// them, so they can be read and tested without any geometry.
var generalPackages = []string{
	"internal/clause",
	"internal/clausetest",
	"internal/condition",
}

// TestGeneralPackagesImportOnlyEachOther fails when a general package
// imports any package of this module that is not itself general, whatever its
// layer.
func TestGeneralPackagesImportOnlyEachOther(t *testing.T) {
	imports := mustProductionImports(t)
	for _, pkg := range generalPackages {
		deps, ok := imports[pkg]
		if !ok {
			t.Errorf("general package %s has no production Go files", pkg)
			continue
		}
		for dep := range deps {
			if _, inModule := layers[dep]; inModule && !slices.Contains(generalPackages, dep) {
				t.Errorf("general package %s imports %s; have the caller pass in what it needs", pkg, dep)
			}
		}
	}
}

// corePackages are the pure calculation core.
var corePackages = []string{
	"internal/pose",
	"internal/bounds",
	"internal/parts",
	"internal/assembly",
	"internal/fit",
	"internal/compare",
	"internal/clause",
	"internal/condition",
}

// coreStandardImports are the standard packages the core may import: pure
// computation, formatting, and concurrency, with no I/O. Add one only after
// checking it does no I/O.
var coreStandardImports = map[string]bool{
	"cmp":          true,
	"errors":       true,
	"fmt":          true,
	"hash/maphash": true, // Pure hashing of a row's partition values in clause.
	"math":         true,
	"math/bits":    true, // Pure population count for sampled fit overlap.
	"math/rand/v2": true, // Each clause run's seed for shuffling tied rows.
	"runtime":      true,
	"slices":       true,
	"sort":         true,
	"strconv":      true,
	"strings":      true,
	"sync":         true,
	"sync/atomic":  true,
	"unicode/utf8": true,
}

// TestPureCoreImports fails when a core package imports a standard package
// outside coreStandardImports.
func TestPureCoreImports(t *testing.T) {
	imports := mustProductionImports(t)
	for _, pkg := range corePackages {
		deps, ok := imports[pkg]
		if !ok {
			t.Errorf("core package %s has no production Go files", pkg)
			continue
		}
		for dep := range deps {
			if _, inModule := layers[dep]; inModule {
				continue // TestImportLayering checks module imports
			}
			if !coreStandardImports[dep] {
				t.Errorf("core package %s imports %s, which is not on the core allowlist", pkg, dep)
			}
		}
	}
}

// TestCoreLeavesQueriesToCallers fails when a core package that calculates
// bike geometry or fit imports a general package. The core computes figures;
// filtering, ordering, grouping, and limiting rows belong to its callers.
func TestCoreLeavesQueriesToCallers(t *testing.T) {
	imports := mustProductionImports(t)
	for _, pkg := range corePackages {
		if slices.Contains(generalPackages, pkg) {
			continue // TestGeneralPackagesImportOnlyEachOther checks these
		}
		deps, ok := imports[pkg]
		if !ok {
			t.Errorf("core package %s has no production Go files", pkg)
			continue
		}
		for _, general := range generalPackages {
			if deps[general] {
				t.Errorf("core package %s imports %s; leave filtering, ordering, grouping, and limiting rows to its callers", pkg, general)
			}
		}
	}
}

// buildOutput lists the gitignored directories that hold build output, given
// relative to the module root. They hold no production Go, and Go's test cache
// checks every file a test's walk reaches before it reuses a result, which
// takes many seconds for the files a Rust build leaves in v2/target.
var buildOutput = []string{"bin", "tmp", "v2/target"}

// walkFiles reads the module's source files once for all tests.
var walkFiles = sync.OnceValues(productionFiles)

// mustProductionFiles returns productionFiles' map, which callers share and
// must not change.
func mustProductionFiles(t *testing.T) map[string]map[string]*ast.File {
	t.Helper()
	files, err := walkFiles()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("found no production Go files")
	}
	return files
}

// mustProductionImports returns, for each package with production files, the
// packages those files import. Module packages are given relative to the module
// root; standard packages keep their import paths.
func mustProductionImports(t *testing.T) map[string]map[string]bool {
	t.Helper()
	out := map[string]map[string]bool{}
	for pkg, files := range mustProductionFiles(t) {
		out[pkg] = map[string]bool{}
		for _, file := range files {
			for _, spec := range file.Imports {
				imp, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					t.Fatal(err)
				}
				out[pkg][strings.TrimPrefix(imp, modulePath)] = true
			}
		}
	}
	return out
}

// productionFiles returns each module directory's non-test Go files, keyed by
// the directory's path relative to the module root and then by file name. Files
// are parsed only through their imports.
func productionFiles() (map[string]map[string]*ast.File, error) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		return nil, fmt.Errorf("module root %s has no go.mod: %w", root, err)
	}
	out := map[string]map[string]*ast.File{}
	fset := token.NewFileSet()
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			name := d.Name()
			if path != root && (strings.HasPrefix(name, ".") || name == "testdata" || slices.Contains(buildOutput, rel)) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly|parser.ParseComments)
		if err != nil {
			return err
		}
		pkg := pathpkg.Dir(rel)
		if _, ok := out[pkg]; !ok {
			out[pkg] = map[string]*ast.File{}
		}
		out[pkg][d.Name()] = file
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
