// Package hare provides basic package structure.
package hare

// Dummy struct.
type Dummy struct {
	Path string
}

// NewDummy instantiates Dummy struct.
func NewDummy(path string) *Dummy {
	return &Dummy{
		Path: path,
	}
}
