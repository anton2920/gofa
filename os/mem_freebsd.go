//go:build freebsd
// +build freebsd

package os

import (
	"unsafe"

	"github.com/anton2920/gofa/bits"
	"github.com/anton2920/gofa/errors"
	"github.com/anton2920/gofa/go/types"
	"github.com/anton2920/gofa/ints"
	"github.com/anton2920/gofa/os/posix/freebsd"
	"github.com/anton2920/gofa/pointers"
)

/* TODO(anton2920): query that info on 'Init'. */
const PageSize = 4096

/* Memory protection flags. */
const (
	AllocateForNothing   = bits.Flags(freebsd.PROT_NONE)
	AllocateForReading   = bits.Flags(freebsd.PROT_READ)
	AllocateForWriting   = bits.Flags(freebsd.PROT_WRITE)
	AllocateForExecution = bits.Flags(freebsd.PROT_EXEC)
)

/* Memory allocation flags. */
const (
	FailIfRangeIsAllocated = bits.Flags(freebsd.MAP_EXCL)
	VirtualMemoryIsShared  = bits.Flags(freebsd.MAP_SHARED)
	VirtualMemoryIsPrivate = bits.Flags(freebsd.MAP_PRIVATE)
)

func AllocateVirtualMemory(size int, err *errors.Error) (unsafe.Pointer, bool) {
	size = ints.AlignUpPow2(size, PageSize)
	return freebsd.Mmap(nil, uint(size), int32(AllocateForReading|AllocateForWriting), freebsd.MAP_ANON|freebsd.MAP_PRIVATE, -1, 0, err)
}

func AllocateSharedVirtualMemory(size int, err *errors.Error) (unsafe.Pointer, bool) {
	size = ints.AlignUpPow2(size, PageSize)
	return freebsd.Mmap(nil, uint(size), int32(AllocateForReading|AllocateForWriting), freebsd.MAP_ANON|freebsd.MAP_SHARED, -1, 0, err)
}

func AllocateFileBackedVirtualMemory(size int, fd Handle, err *errors.Error) (unsafe.Pointer, bool) {
	return freebsd.Mmap(nil, uint(size), int32(AllocateForReading|AllocateForWriting), freebsd.MAP_SHARED, int32(fd), 0, err)
}

func DeallocateVirtualMemory(addr unsafe.Pointer, size int, err *errors.Error) bool {
	return freebsd.Munmap(addr, uint(size), err)
}

func CreateCircularMemoryMapping(realSize int, virtualSize int, err *errors.Error) (unsafe.Pointer, bool) {
	const check = 0xDEADBEEF

	if virtualSize < realSize {
		return nil, err.New().S("real size ").D(realSize).S(" must not be greater than virtual size ").D(virtualSize).OK()
	}

	/* TODO(anton2920): enable mappings backed by large pages. */
	realSize = ints.AlignUpPow2(realSize, PageSize)
	virtualSize = ints.AlignUpPow2(virtualSize, PageSize)

	/* NOTE(anton2920): first argument is SHM_ANON, cannot have that as a variable as Go's checkptr doesn't like it. */
	fd, ok := freebsd.ShmOpen2(*(*string)(unsafe.Pointer(&types.StringHeader{Data: 1, Len: 8})), freebsd.O_RDWR, 0, 0, *(*string)(unsafe.Pointer(&types.StringHeader{Data: 0, Len: 0})), err)
	if !ok {
		return nil, false
	}

	if !freebsd.Ftruncate(fd, int64(realSize), err) {
		freebsd.Close(fd, err)
		return nil, false
	}

	ptr, ok := freebsd.Mmap(nil, uint(virtualSize), freebsd.PROT_NONE, freebsd.MAP_PRIVATE|freebsd.MAP_ANON, -1, 0, err)
	if !ok {
		freebsd.Close(fd, err)
		return nil, false
	}

	for i := 0; i < virtualSize; i += realSize {
		if _, ok := freebsd.Mmap(pointers.Add(ptr, uintptr(i)), uint(realSize), freebsd.PROT_READ|freebsd.PROT_WRITE, freebsd.MAP_SHARED|freebsd.MAP_FIXED, fd, 0, err); !ok {
			freebsd.Munmap(ptr, uint(virtualSize), err)
			freebsd.Close(fd, err)
			return nil, false
		}
	}

	*(*uint32)(ptr) = check
	for i := 0; i < virtualSize; i += realSize {
		if value := *(*uint32)(pointers.Add(ptr, uintptr(i))); value != check {
			freebsd.Munmap(ptr, uint(virtualSize), err)
			freebsd.Close(fd, err)
			return nil, err.New().S("at offset ").D(i).S(" expected to read ").D(check).S(", but got ").D(int(value)).S(" instead").OK()
		}
	}
	*(*uint32)(ptr) = 0

	freebsd.Close(fd, err)
	return ptr, true
}
