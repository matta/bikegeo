// Package query defines the bike, compare, and coverage queries: the documents
// that state them, their resolution against the catalog, and the readouts that
// report their answers.
//
// What makes a decoded query valid, and which field an error names, belong
// here. Decoding belongs to package document, geometry and fitting to the
// packages this one calls, and reading input and printing results to its
// callers.
package query
