package mem_

import (
	"unsafe"

	"github.com/anton2920/gofa/bytes"
	"github.com/anton2920/gofa/debug/debug_"
	"github.com/anton2920/gofa/errors"
	"github.com/anton2920/gofa/ints"
	"github.com/anton2920/gofa/os"
	"github.com/anton2920/gofa/pointers"
)

type CircularBuffer struct {
	Base unsafe.Pointer
	Size int

	Head uintptr
	Tail uintptr
}

func (c *CircularBuffer) Init(size int, err *errors.Error) bool {
	size = ints.AlignUpPow2(size, os.PageSize)

	ptr, ok := os.CreateCircularMemoryMapping(size, 2*size, err)
	if !ok {
		return false
	}

	c.Base = ptr
	c.Size = size

	c.Reset()
	return true
}

func (c *CircularBuffer) Consume(n int) {
	debug_.Assert(n >= 0, "trying to consume a negative value of bytes")
	debug_.Assert(n <= c.UnconsumedLen(), "trying to consume more than ring currently holds")

	c.Head += uintptr(n)
	if c.Head >= uintptr(c.Size) {
		c.Head -= uintptr(c.Size)
		c.Tail -= uintptr(c.Size)
	}
}

func (c *CircularBuffer) Produce(n int) {
	debug_.Assert(n >= 0, "trying to produce a negative value of bytes")
	debug_.Assert(n <= c.RemainingSpace(), "trying to produce more than ring can hold")

	c.Tail += uintptr(n)
}

func (c *CircularBuffer) RemainingByteSlice() []byte {
	return bytes.SliceFromUnsafePointer(pointers.Add(c.Base, c.Tail), c.RemainingSpace())
}

func (c *CircularBuffer) RemainingSpace() int {
	return c.Size - c.UnconsumedLen()
}

func (c *CircularBuffer) Reset() {
	c.Head = 0
	c.Tail = 0
}

func (c *CircularBuffer) UnconsumedLen() int {
	return int(c.Tail - c.Head)
}

func (c *CircularBuffer) UnconsumedByteSlice() []byte {
	return bytes.SliceFromUnsafePointer(pointers.Add(c.Base, c.Head), c.UnconsumedLen())
}

func (c *CircularBuffer) UnconsumedString() string {
	return bytes.AsString(c.UnconsumedByteSlice())
}

func (c *CircularBuffer) Free(err *errors.Error) bool {
	c.Reset()
	return os.DeallocateVirtualMemory(c.Base, c.Size*2, err)
}
