package sample

import "testing"

func TestLargeRange(t *testing.T) {
	items := []Large{{}}
	sum := 0
	for _, it := range items {
		sum += int(it.Data[0])
	}
	if sum != 0 {
		t.Fatal(sum)
	}
}
