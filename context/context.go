package context

import (
	"unsafe"

	"github.com/anton2920/gofa/errors"
	"github.com/anton2920/gofa/fmt"
	"github.com/anton2920/gofa/log"
	"github.com/anton2920/gofa/mem"
	"github.com/anton2920/gofa/pointers"
)

type Context struct {
	Arena mem.Arena

	Fmt fmt.Formatter
	Log log.Formatter

	Err errors.Error
}

func (ctx *Context) InitWithFourByteSlices(arenaBuf []byte, fmtBuf []byte, logBuf []byte, errBuf []byte) {
	ctx.Arena.InitWithByteSlice(arenaBuf)

	ctx.Fmt.InitWithByteSlice(fmtBuf)
	ctx.Log.InitWithByteSlice(logBuf)

	ctx.Err.InitWithByteSlice(errBuf)
}

func (ctx *Context) InitWithEvenlySplitByteSlice(buf []byte) {
	size := len(buf) / 4
	ctx.InitWithFourByteSlices(buf[0:size], buf[size:2*size], buf[2*size:3*size], buf[3*size:])
}

func (ctx *Context) Noescape() *Context {
	return (*Context)(pointers.UnsafeNoescape(unsafe.Pointer(ctx)))
}
