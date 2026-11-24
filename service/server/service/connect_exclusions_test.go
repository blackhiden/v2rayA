package service

import (
	"errors"
	"testing"

	"github.com/v2rayA/v2rayA/common"
	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/kernel/serverObj"
)

func seedValidationServer(t *testing.T, obj serverObj.ServerObj) int {
	t.Helper()
	index := configure.GetLenServers()
	if err := configure.AppendServers([]*configure.ServerRaw{{ServerObj: obj}}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = configure.RemoveServers([]int{index}) })
	return index + 1
}

func setValidationExclusions(t *testing.T, protocols, transports []string) {
	t.Helper()
	t.Cleanup(func() { _ = configure.SetSetting(configure.NewSetting()) })
	setting := configure.NewSetting()
	setting.BulkAddExcludedProtocols = protocols
	setting.BulkAddExcludedTransports = transports
	if err := configure.SetSetting(setting); err != nil {
		t.Fatal(err)
	}
}

func TestValidateOutboundConnectionsRejectsExcludedProtocol(t *testing.T) {
	setValidationExclusions(t, []string{"vmess"}, nil)
	id := seedValidationServer(t, &serverObj.V2Ray{
		Protocol: "vmess", TLS: "tls", Security: "aes-128-gcm", Net: "ws", Add: "vmess.example", Port: "443",
	})
	err := ValidateOutboundConnections([]configure.NodeRef{{TYPE: configure.ServerType, ID: id}})
	var coded *common.CodedError
	if !errors.As(err, &coded) || coded.Code != "NODE_EXCLUDED" {
		t.Fatalf("error = %v, want NODE_EXCLUDED", err)
	}
}

func TestValidateOutboundConnectionsAllowsNormalizedNode(t *testing.T) {
	setValidationExclusions(t, []string{"vmess"}, []string{"httpupgrade"})
	id := seedValidationServer(t, &serverObj.SOCKS{Protocol: "socks5", Server: "127.0.0.1", Port: 1080})
	if err := ValidateOutboundConnections([]configure.NodeRef{{TYPE: configure.ServerType, ID: id}}); err != nil {
		t.Fatalf("allowed node was rejected: %v", err)
	}
}
