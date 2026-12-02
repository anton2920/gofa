//go:build 386 || amd64
// +build 386 amd64

package cpu

import "github.com/anton2920/gofa/cpu/intel"

func CompareAndSwapUint64(addr *uint64, old uint64, new uint64) bool {
	return intel.CMPXCHGQ(addr, old, new)
}
