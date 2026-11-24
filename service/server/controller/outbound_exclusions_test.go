package controller

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/v2rayA/v2rayA/common"
	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/kernel/serverObj"
)

func putOutboundConnectionsBody(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPut, "/outboundConnections", strings.NewReader(body))
	ctx.Request.Header.Set("Content-Type", "application/json")
	PutOutboundConnections(ctx)
	return recorder
}

func seedServerForExclusionTest(t *testing.T, obj serverObj.ServerObj) int {
	t.Helper()
	index := configure.GetLenServers()
	if err := configure.AppendServers([]*configure.ServerRaw{{ServerObj: obj}}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = configure.RemoveServers([]int{index}) })
	return index + 1
}

func seedSubscriptionForExclusionTest(t *testing.T, servers ...serverObj.ServerObj) int {
	t.Helper()
	index := configure.GetLenSubscriptions()
	raws := make([]configure.ServerRaw, 0, len(servers))
	for _, obj := range servers {
		raws = append(raws, configure.ServerRaw{ServerObj: obj})
	}
	if err := configure.AppendSubscriptions([]*configure.SubscriptionRaw{{Address: "https://example.test/sub", Servers: raws}}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = configure.RemoveSubscriptions([]int{index}) })
	return index
}

func setExclusionsForTest(t *testing.T, protocols, transports []string) {
	t.Helper()
	resetSetting(t)
	setting := configure.NewSetting()
	setting.BulkAddExcludedProtocols = protocols
	setting.BulkAddExcludedTransports = transports
	if err := configure.SetSetting(setting); err != nil {
		t.Fatal(err)
	}
}

func connectedIDs(t *testing.T, outbound string) []int {
	t.Helper()
	refs := configure.GetConnectedServersByOutbound(outbound)
	ids := make([]int, 0, refs.Len())
	for _, ref := range refs.Get() {
		ids = append(ids, ref.ID)
	}
	return ids
}

func seedExistingConnection(t *testing.T, id int) {
	t.Helper()
	if err := configure.OverwriteConnects(&configure.NodeRefs{Touches: []*configure.NodeRef{{
		TYPE: configure.ServerType, ID: id, Outbound: "proxy",
	}}}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = configure.ClearConnects("proxy") })
}

func TestPutOutboundConnectionsRejectsExcludedProtocolWithoutPartialUpdate(t *testing.T) {
	setExclusionsForTest(t, []string{"vmess"}, nil)
	excluded := seedServerForExclusionTest(t, &serverObj.V2Ray{
		Protocol: "vmess", TLS: "tls", Security: "aes-128-gcm", Net: "ws", Add: "vmess.example", Port: "443",
	})
	allowed := seedServerForExclusionTest(t, &serverObj.SOCKS{Protocol: "socks5", Server: "127.0.0.1", Port: 1080})
	seedExistingConnection(t, allowed)

	recorder := putOutboundConnectionsBody(t, fmt.Sprintf(`{"outbound":"proxy","touches":[{"_type":"server","id":%d}]}`, excluded))
	if code, errorCode := codeOf(t, recorder); code != common.FAIL || errorCode != "NODE_EXCLUDED" {
		t.Fatalf("excluded protocol answered %s", recorder.Body.String())
	}
	if got, want := connectedIDs(t, "proxy"), []int{allowed}; !reflect.DeepEqual(got, want) {
		t.Fatalf("connections changed to %v, want %v", got, want)
	}
}

func TestPutOutboundConnectionsRejectsExcludedTransportFromSubscription(t *testing.T) {
	setExclusionsForTest(t, nil, []string{"httpupgrade"})
	sub := seedSubscriptionForExclusionTest(t,
		&serverObj.SOCKS{Protocol: "socks5", Server: "127.0.0.1", Port: 1080},
		&serverObj.V2Ray{Protocol: "vless", TLS: "tls", Net: "httpupgrade", Add: "vless.example", Port: "443"},
	)
	allowed := seedServerForExclusionTest(t, &serverObj.SOCKS{Protocol: "socks5", Server: "127.0.0.1", Port: 1081})
	seedExistingConnection(t, allowed)

	recorder := putOutboundConnectionsBody(t, fmt.Sprintf(`{"outbound":"proxy","touches":[{"_type":"subscriptionServer","id":2,"sub":%d}]}`, sub))
	if code, errorCode := codeOf(t, recorder); code != common.FAIL || errorCode != "NODE_EXCLUDED" {
		t.Fatalf("excluded transport answered %s", recorder.Body.String())
	}
	if got, want := connectedIDs(t, "proxy"), []int{allowed}; !reflect.DeepEqual(got, want) {
		t.Fatalf("connections changed to %v, want %v", got, want)
	}
}

func TestPutOutboundConnectionsRejectsHardDisabledNode(t *testing.T) {
	setExclusionsForTest(t, nil, nil)
	disabled := seedServerForExclusionTest(t, &serverObj.V2Ray{
		Protocol: "vless", TLS: "tls", Net: "xhttp", Add: "xhttp.example", Port: "443",
	})
	allowed := seedServerForExclusionTest(t, &serverObj.SOCKS{Protocol: "socks5", Server: "127.0.0.1", Port: 1080})
	seedExistingConnection(t, allowed)

	recorder := putOutboundConnectionsBody(t, fmt.Sprintf(`{"outbound":"proxy","touches":[{"_type":"server","id":%d}]}`, disabled))
	if code, errorCode := codeOf(t, recorder); code != common.FAIL || errorCode != "NODE_DISABLED" {
		t.Fatalf("hard-disabled node answered %s", recorder.Body.String())
	}
	if got, want := connectedIDs(t, "proxy"), []int{allowed}; !reflect.DeepEqual(got, want) {
		t.Fatalf("connections changed to %v, want %v", got, want)
	}
}

func TestPutOutboundConnectionsFailsClosedOnUnresolvableTouch(t *testing.T) {
	setExclusionsForTest(t, nil, nil)
	allowed := seedServerForExclusionTest(t, &serverObj.SOCKS{Protocol: "socks5", Server: "127.0.0.1", Port: 1080})
	seedExistingConnection(t, allowed)

	recorder := putOutboundConnectionsBody(t, `{"outbound":"proxy","touches":[{"_type":"server","id":9999}]}`)
	if code, errorCode := codeOf(t, recorder); code != common.FAIL || errorCode != "NODE_UNRESOLVABLE" {
		t.Fatalf("unresolvable touch answered %s", recorder.Body.String())
	}
	if got, want := connectedIDs(t, "proxy"), []int{allowed}; !reflect.DeepEqual(got, want) {
		t.Fatalf("connections changed to %v, want %v", got, want)
	}
}

func TestPutOutboundConnectionsAcceptsAllowedNodes(t *testing.T) {
	setExclusionsForTest(t, []string{"vmess"}, []string{"httpupgrade"})
	allowed := seedServerForExclusionTest(t, &serverObj.SOCKS{Protocol: "socks5", Server: "127.0.0.1", Port: 1080})

	recorder := putOutboundConnectionsBody(t, fmt.Sprintf(`{"outbound":"proxy","touches":[{"_type":"server","id":%d}]}`, allowed))
	if code, _ := codeOf(t, recorder); code != common.SUCCESS {
		t.Fatalf("allowed node answered %s", recorder.Body.String())
	}
	if got, want := connectedIDs(t, "proxy"), []int{allowed}; !reflect.DeepEqual(got, want) {
		t.Fatalf("connections = %v, want %v", got, want)
	}
}
