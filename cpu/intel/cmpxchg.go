package intel

//go:nosplit
func CMPXCHGQ(addr *uint64, old uint64, new uint64) (swapped bool)
