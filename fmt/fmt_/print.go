package fmt_

import (
	"github.com/anton2920/gofa/errors"
	"github.com/anton2920/gofa/fmt"
	"github.com/anton2920/gofa/os"
)

func Fprint(h os.Handle, f *fmt.Formatter, err *errors.Error) (int, bool) {
	return os.WriteToFile(h, f.Bytes(), err)
}

func Fprintln(h os.Handle, f *fmt.Formatter, err *errors.Error) (int, bool) {
	return os.WriteToFile(h, f.Ln().Bytes(), err)
}

func Eprint(f *fmt.Formatter, err *errors.Error) (int, bool) {
	return Fprint(os.StandardErrorStream, f, err)
}

func Eprintln(f *fmt.Formatter, err *errors.Error) (int, bool) {
	return Fprintln(os.StandardErrorStream, f, err)
}

func Print(f *fmt.Formatter, err *errors.Error) (int, bool) {
	return Fprint(os.StandardOutputStream, f, err)
}

func Println(f *fmt.Formatter, err *errors.Error) (int, bool) {
	return Fprintln(os.StandardOutputStream, f, err)
}
