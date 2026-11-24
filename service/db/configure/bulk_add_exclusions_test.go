package configure

import (
	"reflect"
	"testing"

	jsoniter "github.com/json-iterator/go"
	"github.com/v2rayA/v2rayA/common"
)

func TestNewSettingHasNonNilBulkAddExclusionSlices(t *testing.T) {
	setting := NewSetting()
	if setting.BulkAddExcludedProtocols == nil {
		t.Fatal("BulkAddExcludedProtocols is nil")
	}
	if setting.BulkAddExcludedTransports == nil {
		t.Fatal("BulkAddExcludedTransports is nil")
	}
	if len(setting.BulkAddExcludedProtocols) != 0 || len(setting.BulkAddExcludedTransports) != 0 {
		t.Fatalf("fresh exclusions = %v/%v, want empty", setting.BulkAddExcludedProtocols, setting.BulkAddExcludedTransports)
	}
}

func TestBulkAddExclusionFieldsSurviveFillEmpty(t *testing.T) {
	for _, raw := range []string{
		`{}`,
		`{"bulkAddExcludedProtocols":[],"bulkAddExcludedTransports":[]}`,
	} {
		var setting Setting
		if err := jsoniter.Unmarshal([]byte(raw), &setting); err != nil {
			t.Fatal(err)
		}
		if err := common.FillEmpty(&setting, NewSetting()); err != nil {
			t.Fatal(err)
		}
		if setting.BulkAddExcludedProtocols == nil || setting.BulkAddExcludedTransports == nil {
			t.Fatalf("%s left a nil exclusion slice", raw)
		}
		if len(setting.BulkAddExcludedProtocols) != 0 || len(setting.BulkAddExcludedTransports) != 0 {
			t.Fatalf("%s stored %v/%v, want empty", raw, setting.BulkAddExcludedProtocols, setting.BulkAddExcludedTransports)
		}
	}
}

func TestNormalizeBulkAddExclusionsMapsAliasesAndDeduplicates(t *testing.T) {
	protocols, err := NormalizeBulkAddExclusions(
		[]string{" SS ", "ssr", "SOCKS5", "https", "trojan-go", "HYSTERIA", "ss"},
		BulkAddExclusionProtocolOptions,
	)
	if err != nil {
		t.Fatal(err)
	}
	wantProtocols := []string{"shadowsocks", "shadowsocksr", "socks", "http", "trojan", "hysteria2"}
	if !reflect.DeepEqual(protocols, wantProtocols) {
		t.Fatalf("protocols = %v, want %v", protocols, wantProtocols)
	}

	transports, err := NormalizeBulkAddExclusions([]string{"RAW", "mkcp", "xhttp"}, BulkAddExclusionTransportOptions)
	if err != nil {
		t.Fatal(err)
	}
	wantTransports := []string{"tcp", "kcp", "xhttp"}
	if !reflect.DeepEqual(transports, wantTransports) {
		t.Fatalf("transports = %v, want %v", transports, wantTransports)
	}
}

func TestNormalizeBulkAddExclusionsRejectsUnknownValues(t *testing.T) {
	if _, err := NormalizeBulkAddExclusions([]string{"bogus"}, BulkAddExclusionProtocolOptions); err == nil {
		t.Fatal("unknown protocol was accepted")
	}
	if _, err := NormalizeBulkAddExclusions([]string{"xhttp"}, BulkAddExclusionProtocolOptions); err == nil {
		t.Fatal("transport value was accepted as a protocol")
	}
}

func TestIsBulkAddExcludedIgnoresEmptyTransportAndComparesCaseInsensitively(t *testing.T) {
	setting := &Setting{
		BulkAddExcludedProtocols:  []string{"VMess"},
		BulkAddExcludedTransports: []string{"HTTPUPGRADE"},
	}
	if !IsBulkAddExcluded(setting, "VMESS", "") {
		t.Fatal("protocol exclusion did not match case-insensitively")
	}
	if !IsBulkAddExcluded(setting, "vless", "httpupgrade") {
		t.Fatal("transport exclusion did not match case-insensitively")
	}
	if IsBulkAddExcluded(setting, "vless", "") {
		t.Fatal("empty transport matched a transport exclusion")
	}
	if IsBulkAddExcluded(nil, "vmess", "ws") {
		t.Fatal("nil setting excluded a node")
	}
}

func TestBulkAddExclusionOptionsAreDisplayOnly(t *testing.T) {
	options := GetBulkAddExclusionOptions()
	if !reflect.DeepEqual(options.Protocols, BulkAddExclusionProtocolOptions) {
		t.Fatalf("protocols = %v, want %v", options.Protocols, BulkAddExclusionProtocolOptions)
	}
	if !reflect.DeepEqual(options.Transports, BulkAddExclusionTransportOptions) {
		t.Fatalf("transports = %v, want %v", options.Transports, BulkAddExclusionTransportOptions)
	}
	if len(options.AlwaysExcluded.Protocols) != 0 {
		t.Fatalf("always-excluded protocols = %v, want empty", options.AlwaysExcluded.Protocols)
	}
	if !reflect.DeepEqual(options.AlwaysExcluded.Transports, []string{"xhttp"}) {
		t.Fatalf("always-excluded transports = %v", options.AlwaysExcluded.Transports)
	}
	if len(options.AlwaysExcluded.Policies) != 1 || options.AlwaysExcluded.Policies[0].Value != BulkAddExclusionPolicyInsecureVMessVLESS {
		t.Fatalf("always-excluded policies = %+v", options.AlwaysExcluded.Policies)
	}

	options.Protocols[0] = "mutated"
	if GetBulkAddExclusionOptions().Protocols[0] == "mutated" {
		t.Fatal("mutating returned options changed the catalog")
	}
}
