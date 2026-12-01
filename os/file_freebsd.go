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
func CloseHandle(f Handle, err *errors.Error) bool {
	return freebsd.Close(int32(f), err)
}

//go:nosplit
func ReadFromFile(f Handle, buf []byte, err *errors.Error) (int, bool) {
	return freebsd.Read(int32(f), buf, err)
}

//go:nosplit
func ReadFromFileAt(f Handle, buf []byte, offt int64, err *errors.Error) (int, bool) {
	return freebsd.Pread(int32(f), buf, offt, err)
}

func WriteToFile(f Handle, buf []byte, err *errors.Error) (int, bool) {
	return freebsd.Write(int32(f), buf, err)
}

//go:nosplit
func WriteToFileAt(f Handle, buf []byte, offt int64, err *errors.Error) (int, bool) {
	return freebsd.Pwrite(int32(f), buf, offt, err)
}

//go:nosplit
func ResizeFile(f Handle, size int, err *errors.Error) bool {
	return freebsd.Ftruncate(int32(f), int64(size), err)
}

func ToggleHandleFlags(f Handle, toggle bits.Flags, err *errors.Error) bool {
	_flags, ok := freebsd.Fcntl(int32(f), freebsd.F_GETFL, 0, err)
	if !ok {
		return err.Wrap("failed to get handle status flags")
	}
	flags := bits.Flags(_flags)

	flags.Toggle(toggle)
	if _, ok := freebsd.Fcntl(int32(f), freebsd.F_SETFL, int32(flags), err); !ok {
		return err.Wrap("failed to set handle status flags")
	}
	return true
}
