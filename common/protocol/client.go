package protocol

import (
	"github.com/xtls/xray-core/common/errors"
	"github.com/xtls/xray-core/common/net"
)

func NewServerDestination(address *net.IPOrDomain, port uint32) (net.Destination, error) {
	if address == nil {
		return new(net.Destination), errors.New("server address is not set")
	}
	dest := net.TCPDestination(address.AsAddress(), net.Port(port))
	return dest, nil
}
