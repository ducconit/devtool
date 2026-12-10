package vendorpkg

type Big [128]byte

func Copy(b Big) Big {
	return b
}
