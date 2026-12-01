package errors

import (
	"unsafe"

	"github.com/anton2920/gofa/pointers"
)

type Error struct {
	Fmt  [2]Formatter
	Code [2]int
	Curr int
}

var fmtStub Formatter

func (err *Error) InitWithUnsafePointer(ptr unsafe.Pointer, n int) *Error {
	half := n / 2

	err.Fmt[0].InitWithUnsafePointer(ptr, half)
	err.Fmt[1].InitWithUnsafePointer(pointers.Add(ptr, uintptr(half)), half)

	return err.Reset()
}

func (err *Error) InitWithBytePointer(ptr *byte, n int) *Error {
	return err.InitWithUnsafePointer(unsafe.Pointer(ptr), n)
}

func (err *Error) InitWithByteSlice(buf []byte) *Error {
	return err.InitWithBytePointer(&buf[0], len(buf))
}

func (err *Error) OK() bool {
	if err != nil {
		return len(err.Error()) == 0
	}
	return false
}

func (err *Error) Error() string {
	if err != nil {
		return err.Fmt[err.Curr].String()
	}
	return ""
}

func (err *Error) ErrorCode() int {
	if err != nil {
		return err.Code[err.Curr]
	}
	return 0
}

func (err *Error) OldError() string {
	if err != nil {
		return err.Fmt[1-err.Curr].String()
	}
	return ""
}

func (err *Error) OldErrorCode() int {
	if err != nil {
		return err.Code[1-err.Curr]
	}
	return 0
}

func (err *Error) New() *Formatter {
	return err.NewWithCode(0)
}

func (err *Error) NewWithCode(code int) *Formatter {
	if err != nil {
		err.Curr = 1 - err.Curr
		err.Code[err.Curr] = code
		return err.Fmt[err.Curr].Reset()
	}
	return &fmtStub
}

func (err *Error) Wrap(msg string) bool {
	return err.WrapWithCode(msg, 0)
}

func (err *Error) WrapWithCode(msg string, code int) bool {
	return err.NewWithCode(code).S(msg).S(": ").Old(err).OK()
}

func (err *Error) Reset() *Error {
	if err != nil {
		for i := 0; i < 2; i++ {
			err.Fmt[i].Reset()
			err.Code[i] = 0
		}
		err.Curr = 0
	}
	return err
}
