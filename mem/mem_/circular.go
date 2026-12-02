package mem_

import (
	"unsafe"

	"github.com/anton2920/gofa/bytes"
	"github.com/anton2920/gofa/errors"
	"github.com/anton2920/gofa/ints"
	"github.com/anton2920/gofa/os"
)

/* TODO(anton2920): rebuild without []byte in the structure. */
type CircularBuffer struct {
	Buffer []byte
	Head   int
	Tail   int
}

func (c *CircularBuffer) Init(size int, err *errors.Error) bool {
	size = ints.AlignUpPow2(size, os.PageSize)

	ptr, ok := os.CreateCircularMemoryMapping(size, 2*size, err)
	if !ok {
		return false
	}

	c.Buffer = bytes.SliceFromUnsafePointer(ptr, 2*size)
	return true
}

func (c *CircularBuffer) Consume(n int) {
	c.Head += n
	if c.Head > len(c.Buffer)/2 {
		c.Head -= len(c.Buffer) / 2
		c.Tail -= len(c.Buffer) / 2
	}
}

func (c *CircularBuffer) Produce(n int) {
	c.Tail += n
}

func (c *CircularBuffer) RemainingByteSlice() []byte {
	return c.Buffer[c.Tail : c.Head+len(c.Buffer)/2]
}

func (c *CircularBuffer) RemainingSpace() int {
	return (len(c.Buffer) / 2) - (c.Tail - c.Head)
}

func (c *CircularBuffer) Reset() {
	c.Head = 0
	c.Tail = 0
}

func (c *CircularBuffer) UnconsumedLen() int {
	return c.Tail - c.Head
}

func (c *CircularBuffer) UnconsumedByteSlice() []byte {
	return c.Buffer[c.Head : c.Head+c.UnconsumedLen()]
}

func (c *CircularBuffer) UnconsumedString() string {
	return bytes.AsString(c.UnconsumedByteSlice())
}

func (c *CircularBuffer) Free(err *errors.Error) bool {
	return os.DeallocateVirtualMemory(unsafe.Pointer(&c.Buffer[0]), len(c.Buffer), err)
}
