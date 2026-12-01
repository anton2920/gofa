//go:build freebsd
// +build freebsd

package os

import (
	"unsafe"

	"github.com/anton2920/gofa/errors"
	"github.com/anton2920/gofa/os/posix/freebsd"
)

type AddressFamily uint8

const (
	AddressFamilyInternet = AddressFamily(freebsd.AF_INET)
)

type NetworkAddress struct {
	Len    uint8
	Family AddressFamily
	Data   [14]byte
}

type InternetAddress struct {
	Len     uint8
	Family  AddressFamily
	Port    uint16
	Address uint32
	_       [8]byte
}

type ProtocolFamily int32

const (
	ProtocolFamilyInternet = ProtocolFamily(freebsd.PF_INET)
)

type SocketType int32

const (
	SocketTypeStream = SocketType(freebsd.SOCK_STREAM)
)

type Protocol int32

type SocketOptionLevel int32

const (
	SocketOptionLevelSocket = SocketOptionLevel(freebsd.SOL_SOCKET)
	SocketOptionLevelTCP    = SocketOptionLevel(freebsd.IPPROTO_TCP)
)

type SocketOptionName int32

const (
	SocketOptionReuseLocalAddress                         = SocketOptionName(freebsd.SO_REUSEADDR)
	SocketOptionReuseLocalAddressAndPort                  = SocketOptionName(freebsd.SO_REUSEPORT)
	SocketOptionReuseLocalAddressAndPortWithLoadBalancing = SocketOptionName(freebsd.SO_REUSEPORT_LB)

	SocketOptionTCPNoDelay = SocketOptionName(freebsd.TCP_NODELAY)
)

func SocketOptionName2SocketOptionLevel(name SocketOptionName) SocketOptionLevel {
	switch name {
	case SocketOptionReuseLocalAddress:
		return SocketOptionLevelSocket
	case SocketOptionReuseLocalAddressAndPort:
		return SocketOptionLevelSocket
	case SocketOptionReuseLocalAddressAndPortWithLoadBalancing:
		return SocketOptionLevelSocket
	case SocketOptionTCPNoDelay:
		return SocketOptionLevelTCP
	}
	return 0
}

func (ia *InternetAddress) AsNetworkAddressPointer() *NetworkAddress {
	return (*NetworkAddress)(unsafe.Pointer(ia))
}

func CreateNetworkSocket(pf ProtocolFamily, typ SocketType, proto Protocol, err *errors.Error) (Handle, bool) {
	s, ok := freebsd.Socket(int32(pf), int32(typ), int32(proto), err)
	return Handle(s), ok
}

func BindSocketToAddress(s Handle, addr *NetworkAddress, addrLen uint32, err *errors.Error) bool {
	return freebsd.Bind(int32(s), (*freebsd.Sockaddr)(unsafe.Pointer(addr)), addrLen, err)
}

func ListenForIncomingConnections(s Handle, backlog int, err *errors.Error) bool {
	return freebsd.Listen(int32(s), int32(backlog), err)
}

func AcceptIncomingConnection(s Handle, addr *NetworkAddress, addrLen *uint32, err *errors.Error) (Handle, bool) {
	c, ok := freebsd.Accept(int32(s), (*freebsd.Sockaddr)(unsafe.Pointer(addr)), addrLen, err)
	return Handle(c), ok
}

func ConnectToAddress(s Handle, addr *NetworkAddress, addrLen uint32, err *errors.Error) bool {
	return freebsd.Connect(int32(s), (*freebsd.Sockaddr)(unsafe.Pointer(addr)), addrLen, err)
}

func SetSocketOption(s Handle, level SocketOptionLevel, name SocketOptionName, val unsafe.Pointer, valLen uint32, err *errors.Error) bool {
	return freebsd.Setsockopt(int32(s), int32(level), int32(name), val, valLen, err)
}
