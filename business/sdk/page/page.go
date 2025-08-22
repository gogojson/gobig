// Package page provides pagination utilities.
package page

// Page represents pagination parameters.
type Page struct {
	Number int `json:"page"`
	Size   int `json:"size"`
}

// Offset calculates the offset for database queries.
func (p Page) Offset() int {
	return (p.Number - 1) * p.Size
}

// Document represents paginated results.
type Document[T any] struct {
	Items       []T `json:"items"`
	Total       int `json:"total"`
	Page        int `json:"page"`
	Size        int `json:"size"`
	HasNext     bool `json:"has_next"`
	HasPrevious bool `json:"has_previous"`
}