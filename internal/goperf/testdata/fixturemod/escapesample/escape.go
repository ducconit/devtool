package escapesample

import "fmt"

type SmallBox struct {
	A int
}

type BigBox struct {
	Buf [128]byte
}

var sinkAny any
var sinkPtr *SmallBox

// Ordinary escape outside loop, non-interface, small struct -> filtered out when EscapeAll=false.
func OrdinarySmallReturn() *SmallBox {
	s := SmallBox{A: 1}
	return &s
}

// Ordinary error formatting outside loop -> filtered out when EscapeAll=false.
func OrdinaryErrorf(id int) error {
	return fmt.Errorf("missing item %d", id)
}

// High-impact 1: escape inside loop.
func LoopEscape(n int) []*SmallBox {
	out := make([]*SmallBox, 0, n)
	for i := 0; i < n; i++ {
		s := SmallBox{A: i}
		out = append(out, &s)
	}
	return out
}

// High-impact 2: interface boxing escape.
func InterfaceBoxingEscape(x int) {
	s := SmallBox{A: x}
	sinkAny = s
}

// High-impact 3: large struct heap escape.
func LargeStructEscape() *BigBox {
	b := BigBox{}
	return &b
}

// Non-escaping code to ensure sinkPtr usage compiles cleanly.
func KeepAlive() {
	v := SmallBox{A: 2}
	sinkPtr = &v
}
