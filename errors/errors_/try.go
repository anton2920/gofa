package errors_

import "github.com/anton2920/gofa/errors"

type Try_ bool

func Try(ok bool) Try_ {
	return Try_(ok)
}

func (ok Try_) Check(err *errors.Error, msg string) {
	if !ok {
		Check(err, msg)
	}
}
