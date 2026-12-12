package kata

import "testing"

func TestRingFIFOAcrossWraps(t *testing.T) {
	r := New(3)
	next, want := 0, 0
	for range 5 {
		for r.Push(next) {
			next++
		}
		if r.Len() != 3 {
			t.Fatalf("Len = %d, want 3", r.Len())
		}
		for range 2 {
			v, ok := r.Pop()
			if !ok || v != want {
				t.Fatalf("Pop = %d %v, want %d", v, ok, want)
			}
			want++
		}
	}
}

func TestRingEmptyAndZero(t *testing.T) {
	if _, ok := New(2).Pop(); ok {
		t.Fatal("Pop on empty ring")
	}
	if r := New(0); r.Push(1) || r.Len() != 0 {
		t.Fatal("zero capacity accepts nothing")
	}
}

func TestRingNoAllocs(t *testing.T) {
	r := New(4)
	ok := true
	allocs := testing.AllocsPerRun(100, func() {
		ok = r.Push(1) && ok
		_, popped := r.Pop()
		ok = popped && ok
	})
	if !ok || allocs != 0 {
		t.Fatalf("ok = %v, allocs = %v", ok, allocs)
	}
}
