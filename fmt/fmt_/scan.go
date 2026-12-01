package fmt_

import (
	"github.com/anton2920/gofa/errors"
	"github.com/anton2920/gofa/fmt"
	"github.com/anton2920/gofa/os"
)

func Fscan(f os.Handle, s *fmt.Scanner, err *errors.Error) *fmt.Scanner {
	s.Reset()
	n, ok := os.ReadFromFile(f, s.Buffer[s.Pos:], err)
	if !ok {
		n = 0
	}
	s.MaxPos = n
	return s
}

func Scan(s *fmt.Scanner, err *errors.Error) *fmt.Scanner {
	return Fscan(os.StandardInputStream, s, err)
}
