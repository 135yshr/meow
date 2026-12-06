// Package gotable holds the exported names of the Go packages the playground
// can reach, each with its value, so the interpreter can call them through the
// same bridge a compiled program uses.
//
// Only the playground imports it: the compiler and the CLI do not, so none of
// these packages is linked into them on its account.
package gotable

//go:generate go run ./gen
