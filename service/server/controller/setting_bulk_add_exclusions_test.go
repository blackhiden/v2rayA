package controller

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/v2rayA/v2rayA/common"
	"github.com/v2rayA/v2rayA/db/configure"
)

func bulkAddExclusionContext(method, path, body string) (*gin.Context, *httptest.ResponseRecorder) {
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(method, path, strings.NewReader(body))
	ctx.Request.Header.Set("Content-Type", "application/json")
	return ctx, recorder
}

func TestGetSettingExposesBulkAddExclusionOptions(t *testing.T) {
	resetSetting(t)
	ctx, recorder := bulkAddExclusionContext(http.MethodGet, "/setting", "")
	GetSetting(ctx)

	var response struct {
		Code common.Code `json:"code"`
		Data struct {
			Setting                 configure.Setting                 `json:"setting"`
			BulkAddExclusionOptions configure.BulkAddExclusionOptions `json:"bulkAddExclusionOptions"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Code != common.SUCCESS {
		t.Fatalf("GET /setting answered %s", recorder.Body.String())
	}
	if !reflect.DeepEqual(response.Data.Setting.BulkAddExcludedProtocols, []string{}) ||
		!reflect.DeepEqual(response.Data.Setting.BulkAddExcludedTransports, []string{}) {
		t.Fatalf("setting arrays = %v/%v, want empty", response.Data.Setting.BulkAddExcludedProtocols, response.Data.Setting.BulkAddExcludedTransports)
	}
	options := response.Data.BulkAddExclusionOptions
	if !reflect.DeepEqual(options.Protocols, configure.BulkAddExclusionProtocolOptions) {
		t.Fatalf("protocol options = %v", options.Protocols)
	}
	if !reflect.DeepEqual(options.Transports, configure.BulkAddExclusionTransportOptions) {
		t.Fatalf("transport options = %v", options.Transports)
	}
	if !reflect.DeepEqual(options.AlwaysExcluded.Transports, []string{"xhttp"}) {
		t.Fatalf("always-excluded transports = %v", options.AlwaysExcluded.Transports)
	}
	if len(options.AlwaysExcluded.Policies) != 1 || options.AlwaysExcluded.Policies[0].Value != configure.BulkAddExclusionPolicyInsecureVMessVLESS {
		t.Fatalf("always-excluded policies = %+v", options.AlwaysExcluded.Policies)
	}
}

func TestPutBulkAddExclusionsPersistsAndPreservesPartialBody(t *testing.T) {
	resetSetting(t)
	ctx, recorder := bulkAddExclusionContext(http.MethodPut, "/bulkAddExclusions", `{"bulkAddExcludedProtocols":[" SS ","vmess","ss"],"bulkAddExcludedTransports":["RAW","httpupgrade"]}`)
	PutBulkAddExclusions(ctx)
	if code, _ := codeOf(t, recorder); code != common.SUCCESS {
		t.Fatalf("valid save answered %s", recorder.Body.String())
	}
	setting := configure.GetSettingNotNil()
	if want := []string{"shadowsocks", "vmess"}; !reflect.DeepEqual(setting.BulkAddExcludedProtocols, want) {
		t.Fatalf("protocols = %v, want %v", setting.BulkAddExcludedProtocols, want)
	}
	if want := []string{"tcp", "httpupgrade"}; !reflect.DeepEqual(setting.BulkAddExcludedTransports, want) {
		t.Fatalf("transports = %v, want %v", setting.BulkAddExcludedTransports, want)
	}

	ctx, recorder = bulkAddExclusionContext(http.MethodPut, "/bulkAddExclusions", `{"bulkAddExcludedProtocols":[]}`)
	PutBulkAddExclusions(ctx)
	if code, _ := codeOf(t, recorder); code != common.SUCCESS {
		t.Fatalf("partial save answered %s", recorder.Body.String())
	}
	setting = configure.GetSettingNotNil()
	if len(setting.BulkAddExcludedProtocols) != 0 {
		t.Fatalf("protocols were not cleared: %v", setting.BulkAddExcludedProtocols)
	}
	if want := []string{"tcp", "httpupgrade"}; !reflect.DeepEqual(setting.BulkAddExcludedTransports, want) {
		t.Fatalf("partial save changed transports to %v, want %v", setting.BulkAddExcludedTransports, want)
	}
}

func TestPutBulkAddExclusionsRejectsUnknownValueWithoutChangingStore(t *testing.T) {
	resetSetting(t)
	initial := configure.NewSetting()
	initial.BulkAddExcludedProtocols = []string{"vmess"}
	initial.BulkAddExcludedTransports = []string{"ws"}
	if err := configure.SetSetting(initial); err != nil {
		t.Fatal(err)
	}

	ctx, recorder := bulkAddExclusionContext(http.MethodPut, "/bulkAddExclusions", `{"bulkAddExcludedProtocols":["vmess","bogus"]}`)
	PutBulkAddExclusions(ctx)
	if code, errorCode := codeOf(t, recorder); code != common.FAIL || errorCode != "BAD_REQUEST" {
		t.Fatalf("unknown value answered %s", recorder.Body.String())
	}
	setting := configure.GetSettingNotNil()
	if !reflect.DeepEqual(setting.BulkAddExcludedProtocols, []string{"vmess"}) ||
		!reflect.DeepEqual(setting.BulkAddExcludedTransports, []string{"ws"}) {
		t.Fatalf("rejected save changed the store to %v/%v", setting.BulkAddExcludedProtocols, setting.BulkAddExcludedTransports)
	}
}

func TestPutBulkAddExclusionsDoesNotRestartTheCore(t *testing.T) {
	resetSetting(t)
	// A running core with an invalid connection makes UpdateSetting fail. The
	// narrow endpoint must still succeed because it only writes the setting.
	runningCoreWithInvalidConnection(t)
	ctx, recorder := bulkAddExclusionContext(http.MethodPut, "/bulkAddExclusions", `{"bulkAddExcludedTransports":["httpupgrade"]}`)
	PutBulkAddExclusions(ctx)
	if code, _ := codeOf(t, recorder); code != common.SUCCESS {
		t.Fatalf("narrow save restarted the core or failed: %s", recorder.Body.String())
	}
	if got := configure.GetSettingNotNil().BulkAddExcludedTransports; !reflect.DeepEqual(got, []string{"httpupgrade"}) {
		t.Fatalf("transports = %v, want [httpupgrade]", got)
	}
}

func TestPutSettingStillValidatesBulkAddExclusions(t *testing.T) {
	resetSetting(t)
	initial := configure.NewSetting()
	initial.BulkAddExcludedProtocols = []string{"vmess"}
	if err := configure.SetSetting(initial); err != nil {
		t.Fatal(err)
	}

	ctx, recorder := bulkAddExclusionContext(http.MethodPut, "/setting", `{"bulkAddExcludedProtocols":["bogus"]}`)
	PutSetting(ctx)
	if code, errorCode := codeOf(t, recorder); code != common.FAIL || errorCode != "BAD_REQUEST" {
		t.Fatalf("unknown value through PUT /setting answered %s", recorder.Body.String())
	}
	if got := configure.GetSettingNotNil().BulkAddExcludedProtocols; !reflect.DeepEqual(got, []string{"vmess"}) {
		t.Fatalf("rejected save changed protocols to %v", got)
	}

	ctx, recorder = bulkAddExclusionContext(http.MethodPut, "/setting", `{"bulkAddExcludedProtocols":["SSR"],"logLevel":"debug"}`)
	PutSetting(ctx)
	if code, _ := codeOf(t, recorder); code != common.SUCCESS {
		t.Fatalf("valid legacy save answered %s", recorder.Body.String())
	}
	setting := configure.GetSettingNotNil()
	if !reflect.DeepEqual(setting.BulkAddExcludedProtocols, []string{"shadowsocksr"}) {
		t.Fatalf("protocols = %v, want [shadowsocksr]", setting.BulkAddExcludedProtocols)
	}
	if setting.LogLevel != "debug" {
		t.Fatalf("unrelated field was not saved: logLevel = %q", setting.LogLevel)
	}
}
