//go:build !unix

package main

import "testing"

// makePipe has nothing to create where named pipes are not files.
func makePipe(t *testing.T, path string) { t.Helper() }
