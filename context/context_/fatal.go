package context_

import (
	"github.com/anton2920/gofa/context"
	"github.com/anton2920/gofa/fmt/fmt_"
	"github.com/anton2920/gofa/os"
)

func Fatal(ctx *context.Context, msg string) {
	ctx.Fmt.Reset().S(msg)
	if !ctx.Err.OK() {
		ctx.Fmt.S(": ").S(ctx.Err.Error())
		if ctx.Err.ErrorCode() > 0 {
			ctx.Fmt.S(" (code=").D(ctx.Err.ErrorCode()).S(")")
		}
	}
	fmt_.Eprintln(&ctx.Fmt, &ctx.Err)
	os.Exit(1)
}
