package userbus

// Event represents user domain events.
type Event struct {
	Type string
	Data interface{}
}