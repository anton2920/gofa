package errors

import (
	"unsafe"

	"github.com/anton2920/gofa/fmt"
)

type Formatter struct {
	Fmt fmt.Formatter
}

func (f *Formatter) InitWithUnsafePointer(ptr unsafe.Pointer, n int) *Formatter {
	f.Fmt.InitWithUnsafePointer(ptr, n)
	return f
}

func (f *Formatter) InitWithBytePointer(ptr *byte, n int) *Formatter {
	return f.InitWithUnsafePointer(unsafe.Pointer(ptr), n)
}

func (f *Formatter) InitWithByteSlice(buf []byte) *Formatter {
	return f.InitWithBytePointer(&buf[0], len(buf))
}

func (f *Formatter) Ln() *Formatter {
	if f != nil {
		return f.Ln()
	}
	return f
}

func (f *Formatter) Old(err *Error) *Formatter {
	if (f != nil) && (err != nil) {
		return f.S(err.OldError())
	}
	return f
}

func (f *Formatter) OldCode(err *Error) *Formatter {
	if (f != nil) && (err != nil) {
		return f.D(err.OldErrorCode())
	}
	return f
}

func (f *Formatter) OK() bool {
	if f != nil {
		return false
	}
	return true
}

func (f *Formatter) String() string {
	if f != nil {
		return f.Fmt.String()
	}
	return ""
}

func (f *Formatter) Reset() *Formatter {
	if f != nil {
		return f.Reset()
	}
	return f
}
