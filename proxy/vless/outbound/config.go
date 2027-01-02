package outbound

import (
	"github.com/xtls/xray-core/common/errors"
	"github.com/xtls/xray-core/common/protocol"
	"github.com/xtls/xray-core/common/uuid"
	"github.com/xtls/xray-core/proxy/vless"
)

func AuthFromConfig(uid string, flow string, encryption string, xorMode uint32, seconds uint32, padding string, reverse *vless.Reverse, testpre uint32, testseed []uint32) (*vless.MemoryAccount, error) {
	id, err := uuid.ParseString(uid)
	if err != nil {
		return nil, errors.New("failed to parse ID").Base(err)
	}
	return &vless.MemoryAccount{
		ID:         protocol.NewID(id),
		Flow:       flow,       // needs parser here?
		Encryption: encryption, // needs parser here?
		XorMode:    xorMode,
		Seconds:    seconds,
		Padding:    padding,
		Reverse:    reverse,
		Testpre:    testpre,
		Testseed:   testseed,
	}, nil
}
