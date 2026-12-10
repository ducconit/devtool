package escapesample

import "testing"

func TestEscapeInTest(t *testing.T) {
	res := LoopEscape(2)
	if len(res) != 2 {
		t.Fatal(len(res))
	}
}
