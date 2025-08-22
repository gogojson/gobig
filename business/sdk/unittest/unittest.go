// Package unittest provides testing utilities for business layer.
package unittest

import "testing"

// Table represents a test table structure.
type Table struct {
	Name string
	Fn   func(t *testing.T)
}

// Run executes table-driven tests.
func Run(t *testing.T, table []Table) {
	for _, tt := range table {
		t.Run(tt.Name, tt.Fn)
	}
}