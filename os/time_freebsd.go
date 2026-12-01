//go:build freebsd
// +build freebsd

package os

import (
	"unsafe"

	"github.com/anton2920/gofa/errors"
	"github.com/anton2920/gofa/os/posix/freebsd"
)

type SecondsWithNanoseconds struct {
	Seconds     int
	Nanoseconds int
}

func BlockForSpecifiedAmountOfTime(t SecondsWithNanoseconds, err *errors.Error) bool {
	return freebsd.Nanosleep((*freebsd.Timespec)(unsafe.Pointer(&t)), nil, err)
}

func GetCurrentTime(t *SecondsWithNanoseconds, err *errors.Error) bool {
	return freebsd.ClockGettime(freebsd.CLOCK_REALTIME, (*freebsd.Timespec)(unsafe.Pointer(t)), err)
}
