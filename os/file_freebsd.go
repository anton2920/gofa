//go:build freebsd
// +build freebsd

package os

import (
	"github.com/anton2920/gofa/bits"
	"github.com/anton2920/gofa/errors"
	"github.com/anton2920/gofa/os/posix/freebsd"
)

/* File open flags. */
const (
	OpenForReading = bits.Flags(1 << iota)
	OpenForWriting
	OpenForAppending
)

/* File creation flags. */
const (
	CreateFileIfItDoesNotExist = bits.Flags(1 << iota)
	FailCreationIfFileExists
	TruncateSizeToZero
)

func OpenOrCreateFile(path string, rw bits.Flags, creat bits.Flags, perms uint, err *errors.Error) (Handle, bool) {
	var rwFlags, creatFlags uint

	/* Read/Write/Append flags. */
	switch {
	case rw.Have(OpenForReading | OpenForAppending):
		rwFlags |= freebsd.O_RDWR | freebsd.O_APPEND
	case rw.Have(OpenForAppending):
		rwFlags |= freebsd.O_WRONLY | freebsd.O_APPEND
	case rw.Have(OpenForReading | OpenForWriting):
		rwFlags |= freebsd.O_RDWR
	case rw.Have(OpenForReading):
		rwFlags |= freebsd.O_RDONLY
	case rw.Have(OpenForWriting):
		rwFlags |= freebsd.O_WRONLY
	}

	/* Create/Excl./Truncate flags. */
	if creat.Have(CreateFileIfItDoesNotExist) {
		creatFlags |= freebsd.O_CREAT
	}
	if creat.Have(FailCreationIfFileExists) {
		creatFlags |= freebsd.O_EXCL
	}
	if creat.Have(TruncateSizeToZero) {
		creatFlags |= freebsd.O_TRUNC
	}

	f, ok := freebsd.Open(path, int32(rwFlags|creatFlags), uint16(perms), err)
	return Handle(f), ok
}

//go:nosplit
func CloseHandle(fd Handle, err *errors.Error) bool {
	return freebsd.Close(int32(fd), err)
}

//go:nosplit
func ReadFromFile(fd Handle, buf []byte, err *errors.Error) (int, bool) {
	return freebsd.Read(int32(fd), buf, err)
}

//go:nosplit
func ReadFromFileAt(fd Handle, buf []byte, offt int64, err *errors.Error) (int, bool) {
	return freebsd.Pread(int32(fd), buf, offt, err)
}

func WriteToFile(fd Handle, buf []byte, err *errors.Error) (int, bool) {
	return freebsd.Write(int32(fd), buf, err)
}

//go:nosplit
func WriteToFileAt(fd Handle, buf []byte, offt int64, err *errors.Error) (int, bool) {
	return freebsd.Pwrite(int32(fd), buf, offt, err)
}

//go:nosplit
func ResizeFile(fd Handle, size int, err *errors.Error) bool {
	return freebsd.Ftruncate(int32(fd), int64(size), err)
}
