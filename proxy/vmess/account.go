package vmess

import (
	"context"
	"strings"

	"google.golang.org/protobuf/proto"

	"github.com/xtls/xray-core/common/errors"
	"github.com/xtls/xray-core/common/protocol"
	"github.com/xtls/xray-core/common/uuid"
)

// MemoryAccount is an in-memory form of VMess account.
type MemoryAccount struct {
	// ID is the main ID of the account.
	ID *protocol.ID
	// Security type of the account. Used for client connections.
	Security SecurityType

	AuthenticatedLengthExperiment bool
	NoTerminationSignal           bool

	Ctx    context.Context
	Cancel context.CancelFunc
}

// Equals implements protocol.Account.
func (a *MemoryAccount) Equals(account protocol.Account) bool {
	vmessAccount, ok := account.(*MemoryAccount)
	if !ok {
		return false
	}
	return a.ID.Equals(vmessAccount.ID)
}

func (a *MemoryAccount) ToProto() proto.Message {
	return &Account{
		Id: a.ID.String(),
	}
}

// AsAccount implements protocol.Account.
func (a *Account) AsAccount() (protocol.Account, error) {
	id, err := uuid.ParseString(a.Id)
	if err != nil {
		return nil, errors.New("failed to parse ID").Base(err)
	}
	protoID := protocol.NewID(id)
	return &MemoryAccount{
		ID: protoID,
	}, nil
}

func (sc *SecurityConfig) GetSecurityType() SecurityType {
	if sc == nil || sc.Type == SecurityType_AUTO {
		if protocol.HasAESGCMHardwareSupport {
			return SecurityType_AES128_GCM
		}
		return SecurityType_CHACHA20_POLY1305
	}
	return sc.Type
}

func GetVMessSecurityFromString(sec string) *SecurityConfig {
	var secType SecurityType
	switch strings.ToLower(sec) {
	case "aes-128-gcm":
		secType = SecurityType_AES128_GCM
	case "chacha20-poly1305":
		secType = SecurityType_CHACHA20_POLY1305
	case "auto":
		secType = SecurityType_AUTO
	default:
		secType = SecurityType_AUTO
	}
	return &SecurityConfig{
		Type: secType,
	}
}
