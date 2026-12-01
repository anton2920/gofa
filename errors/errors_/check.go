package errors_

import "github.com/anton2920/gofa/errors"

func Check(err *errors.Error, msg string) {
	if !err.OK() {
		f := err.New()
		f.S(msg).S(": ").Old(err)
		if err.OldErrorCode() > 0 {
			f.S(" (code=").OldCode(err).S(")")
		}
		Fatal(err)
	}
}
