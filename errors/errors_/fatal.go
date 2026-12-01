package errors_

import (
	"github.com/anton2920/gofa/errors"
	"github.com/anton2920/gofa/fmt/fmt_"
	"github.com/anton2920/gofa/os"
)

func Fatal(err *errors.Error) {
	if !err.OK() {
		fmt_.Eprintln(&err.Fmt[err.Curr].Fmt, nil)
		os.Exit(1)
	}
}
