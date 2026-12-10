package genericsample

import "sync"

type Box[T any] struct {
	V   T
	Buf [128]byte
}

func UseGeneric[T any](b Box[T]) T {
	return b.V
}

func (b Box[T]) ValueMethod() T { return b.V }
func (b *Box[T]) PtrMethod(v T) { b.V = v }

type MuAlias = sync.Mutex

type AliasHolder struct {
	mu MuAlias
}

func CopyAliasParam(a AliasHolder) {}

type RecvSync struct {
	mu sync.Mutex
}

func (r RecvSync) ValueReceiverWithSync() {}
