package oss_

import (
	"unsafe"

	"github.com/anton2920/gofa/errors"
	"github.com/anton2920/gofa/os"
	"github.com/anton2920/gofa/os/posix/freebsd"
	"github.com/anton2920/gofa/sound/oss"
)

/* TODO(anton2920): generalize to all platforms that support OSS. */
var (
	SNDCTL_DSP_SETFMT   = freebsd.IOWR('P', 5, uint(unsafe.Sizeof(int32(0))))
	SNDCTL_DSP_CHANNELS = freebsd.IOWR('P', 6, uint(unsafe.Sizeof(int32(0))))
	SNDCTL_DSP_SPEED    = freebsd.IOWR('P', 2, uint(unsafe.Sizeof(int32(0))))
)

func SetDeviceSampleFormat(fd os.Handle, format oss.SampleFormat, err *errors.Error) bool {
	return freebsd.Ioctl(int32(fd), SNDCTL_DSP_SETFMT, unsafe.Pointer(&format), err)
}

func SetDeviceNumberOfChannels(fd os.Handle, channels int32, err *errors.Error) bool {
	return freebsd.Ioctl(int32(fd), SNDCTL_DSP_CHANNELS, unsafe.Pointer(&channels), err)
}

func SetDeviceSamplingRate(fd os.Handle, rate int32, err *errors.Error) bool {
	return freebsd.Ioctl(int32(fd), SNDCTL_DSP_SPEED, unsafe.Pointer(&rate), err)
}
