package protocol

import (
	"github.com/xtls/xray-core/common/errors"
	"github.com/xtls/xray-core/common/net"
)

func NewServerDestination(address net.IPOrDomain, port uint32) (*net.Destination, err) {
	if address == nil {
		return nil, errors.New("server address is not set")
	}
	dest := net.TCPDestination(spec.Address.AsAddress(), net.Port(spec.Port))
	return dest, nil
}
