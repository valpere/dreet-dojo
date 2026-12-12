package kata

// Ring is a fixed-size FIFO queue.
type Ring struct {
	// TODO
}

// New returns an empty ring of the given capacity.
func New(capacity int) *Ring { return &Ring{} }

// Push adds v; it reports false when the ring is full.
func (r *Ring) Push(v int) bool { return false }

// Pop removes the oldest element.
func (r *Ring) Pop() (int, bool) { return 0, false }

// Len is the number of stored elements.
func (r *Ring) Len() int { return 0 }
