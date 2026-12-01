package event

// Cancelable represents an event that can be canceled.
type Cancelable interface {
	Canceled() bool
}
