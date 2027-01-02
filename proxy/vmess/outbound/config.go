package outbound

import (
	"strings"

	"github.com/xtls/xray-core/common/errors"
	"github.com/xtls/xray-core/common/protocol"
	"github.com/xtls/xray-core/common/uuid"
	"github.com/xtls/xray-core/proxy/vmess"
)

func AuthFromConfig(uid string, sec *vmess.SecurityConfig, tests string) (*vmess.MemoryAccount, error) {
	id, err := uuid.ParseString(uid)
	if err != nil {
		return nil, errors.New("failed to parse ID").Base(err)
	}
	protoID := protocol.NewID(id)
	var AuthenticatedLength, NoTerminationSignal bool
	if strings.Contains(tests, "AuthenticatedLength") {
		AuthenticatedLength = true
	}
	if strings.Contains(tests, "NoTerminationSignal") {
		NoTerminationSignal = true
	}
	return &vmess.MemoryAccount{
		ID:                            protoID,
		Security:                      sec.GetSecurityType(),
		AuthenticatedLengthExperiment: AuthenticatedLength,
		NoTerminationSignal:           NoTerminationSignal,
	}, nil
}
