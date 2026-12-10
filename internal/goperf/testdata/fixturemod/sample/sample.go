package sample

import (
	"io"
	"strings"
	"sync"
)

type Large struct {
	Data [128]byte
}

type Small struct {
	A int64
	B int64
}

// GP001 positive: param, return, and range over large struct by value.
func CopyLargeParam(v Large) int {
	return int(v.Data[0])
}

func ReturnLargeValue() Large {
	return Large{}
}

func RangeLargeSlice(items []Large) int {
	total := 0
	for _, item := range items {
		total += int(item.Data[0])
	}
	return total
}

// GP001 negative: pointer or small struct.
func OkLargePtr(v *Large) *Large {
	return v
}

func OkSmall(v Small) Small {
	return v
}

// GP002 positive: mixed value and pointer receivers.
type Mixed struct {
	X int
}

func (m Mixed) ValueMethod() int  { return m.X }
func (m *Mixed) PtrMethod(v int)  { m.X = v }

// GP002 negative: consistent pointer receivers.
type Consistent struct {
	X int
}

func (c *Consistent) A() int  { return c.X }
func (c *Consistent) B(v int) { c.X = v }

// GP003 positive: slice append in loop without capacity hint.
func UnpreallocatedSlice(src []int) []int {
	var out []int
	for _, v := range src {
		out = append(out, v)
	}
	return out
}

func ZeroCapMakeSlice(src []int) []int {
	out := make([]int, 0)
	for i := 0; i < len(src); i++ {
		out = append(out, src[i])
	}
	return out
}

// GP003 negative: preallocated slice, fixed-length make, or nested inner-loop append.
func PreallocatedSlice(src []int) []int {
	out := make([]int, 0, len(src))
	for _, v := range src {
		out = append(out, v)
	}
	return out
}

func SizedMakeSlice(src []int) []int {
	out := make([]int, 4)
	for _, v := range src {
		out = append(out, v)
	}
	return out
}

func NestedColdAppend(groups [][]int) []int {
	var errs []int
	for _, g := range groups {
		for _, item := range g {
			errs = append(errs, item)
		}
	}
	return errs
}

// GP004 positive: string += inside loop.
func ConcatLoop(parts []string) string {
	var out string
	for _, p := range parts {
		out += p
	}
	return out
}

// GP004 negative: strings.Builder inside loop.
func BuilderLoop(parts []string) string {
	var b strings.Builder
	for _, p := range parts {
		b.WriteString(p)
	}
	return b.String()
}

// GP005 positive: defer inside loop.
func DeferLoop(files []io.Closer) {
	for _, f := range files {
		defer f.Close()
	}
}

// GP005 negative: defer inside extracted helper.
func OkHelperDefer(files []io.Closer) {
	for _, f := range files {
		closeOne(f)
	}
}

func closeOne(c io.Closer) {
	defer c.Close()
}

// GP006 positive: copying struct containing sync.Mutex.
type Guarded struct {
	mu sync.Mutex
	n  int
}

func CopySyncParam(g Guarded) int {
	return g.n
}

func OkSyncPtr(g *Guarded) int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.n
}
