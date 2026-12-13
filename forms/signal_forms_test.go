package forms

import "testing"

func TestBinarySignalDistance(t *testing.T) {
	on := &SignalB_v1a{Value: true}
	off := &SignalB_v1a{Value: false}
	if d, ok := on.DistanceFrom(off); !ok || d != 1 {
		t.Fatalf("a flip: %v %v, want 1 true", d, ok)
	}
	if d, ok := on.DistanceFrom(&SignalB_v1a{Value: true}); !ok || d != 0 {
		t.Fatalf("no change: %v %v, want 0 true", d, ok)
	}
	if _, ok := on.DistanceFrom(&SignalA_v1a{Value: 1}); ok {
		t.Fatal("a binary signal compared itself with an analog one")
	}
}
