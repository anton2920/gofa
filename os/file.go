package os

import (
	"github.com/anton2920/gofa/bits"
	"github.com/anton2920/gofa/errors"
)

func OpenFile(path string, rw bits.Flags, err *errors.Error) (Handle, bool) {
	return OpenOrCreateFile(path, rw, 0, 0, err)
}
