// The check that godoc finds each package's comment in the one file it belongs in.

package layering_test

import "testing"

// TestPackageComments fails when a comment is attached to the package clause of
// any file but the one that holds the package comment: <pkg>.go, or doc.go in a
// package without one. godoc joins every attached comment into the package
// documentation, so a file's own comment needs a blank line before the clause.
func TestPackageComments(t *testing.T) {
	for pkg, files := range mustProductionFiles(t) {
		home := "doc.go"
		for name, file := range files {
			if name == file.Name.Name+".go" {
				home = name
			}
		}
		for name, file := range files {
			if file.Doc != nil && name != home {
				t.Errorf("%s/%s has a comment attached to its package clause; move a package comment to %s, or put a blank line after a file comment", pkg, name, home)
			}
		}
	}
}
