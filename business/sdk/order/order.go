// Package order provides ordering utilities.
package order

// Direction represents sort direction.
type Direction int

const (
	ASC Direction = iota
	DESC
)

// String returns the string representation of the direction.
func (d Direction) String() string {
	switch d {
	case ASC:
		return "ASC"
	case DESC:
		return "DESC"
	default:
		return "ASC"
	}
}