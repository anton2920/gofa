package time_

import (
	"github.com/anton2920/gofa/os"
	"github.com/anton2920/gofa/time"
)

func NowInSeconds() int {
	var t os.SecondsWithNanoseconds
	_ = os.GetCurrentTime(&t, nil)
	return t.Seconds
}

func NowInMilliseconds() int64 {
	return NowInNanoseconds() / time.Millisecond
}

func NowInMicroseconds() int64 {
	return NowInNanoseconds() / time.Microsecond
}

func NowInNanoseconds() int64 {
	var t os.SecondsWithNanoseconds
	_ = os.GetCurrentTime(&t, nil)
	return int64(t.Seconds)*time.Second + int64(t.Nanoseconds)
}
