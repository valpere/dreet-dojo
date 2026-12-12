package kata

// Ring is a fixed-size FIFO queue.
type Ring struct {
	buf         []int
	head, count int
}

// New returns an empty ring of the given capacity.
func New(capacity int) *Ring { return &Ring{buf: make([]int, capacity)} }

// Push adds v; it reports false when the ring is full.
func (r *Ring) Push(v int) bool {
	if r.count == len(r.buf) {
		return false
	}
	r.buf[(r.head+r.count)%len(r.buf)] = v
	r.count++
	return true
}

// Pop removes the oldest element.
func (r *Ring) Pop() (int, bool) {
	if r.count == 0 {
		return 0, false
	}
	v := r.buf[r.head]
	r.head = (r.head + 1) % len(r.buf)
	r.count--
	return v, true
}

// Len is the number of stored elements.
func (r *Ring) Len() int { return r.count }
