package encoding

import (
	"github.com/xtls/xray-core/common/bitmask"
	"github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/common/protocol"
)

const (
	Version = byte(1)
)

var addrParser = protocol.NewAddressParser(
	protocol.AddressFamilyByte(byte(protocol.AddressTypeIPv4), net.AddressFamilyIPv4),
	protocol.AddressFamilyByte(byte(protocol.AddressTypeDomain), net.AddressFamilyDomain),
	protocol.AddressFamilyByte(byte(protocol.AddressTypeIPv6), net.AddressFamilyIPv6),
	protocol.PortThenAddress(),
)

const (
	// 0x01 and 0x02 were legacy setting
	RequestOptionChunkMasking        bitmask.Byte = 0x04
	RequestOptionGlobalPadding       bitmask.Byte = 0x08
	RequestOptionAuthenticatedLength bitmask.Byte = 0x10
)

const (
	ResponseOptionConnectionReuse bitmask.Byte = 0x01 // legacy option that never use now
)
