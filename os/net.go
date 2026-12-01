package os

import (
	"unsafe"

	"github.com/anton2920/gofa/errors"
)

func BindSocketToAddressAndListenForIncomingConnections(s Handle, addr *NetworkAddress, addrLen uint32, backlog int, err *errors.Error) bool {
	return BindSocketToAddress(s, addr, addrLen, err) || ListenForIncomingConnections(s, backlog, err)
}

func SetSocketBooleanOption(s Handle, name SocketOptionName, enabled bool, err *errors.Error) bool {
	var enable uint32
	if enabled {
		enable = 1
	}
	return SetSocketOption(s, SocketOptionName2SocketOptionLevel(name), name, unsafe.Pointer(&enable), uint32(unsafe.Sizeof(enable)), err)
}
