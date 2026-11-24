package touch

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/kernel/serverObj"
)

func TestServerRawsToServersIncludesFilterAndDisableMetadata(t *testing.T) {
	servers := serverRawsToServers([]configure.ServerRaw{
		{
			ServerObj: &serverObj.V2Ray{
				Ps:       "VMess TLS",
				Add:      "proxy.example",
				Port:     "443",
				Protocol: "vmess",
				Security: "aes-128-gcm",
				TLS:      "tls",
			},
		},
		{
			ServerObj: &serverObj.V2Ray{
				Ps:       "VLESS TLS none",
				Add:      "vless.example",
				Port:     "443",
				Protocol: "vless",
				TLS:      "tls",
			},
		},
	})

	if len(servers) != 2 {
		t.Fatalf("server count = %d, want 2", len(servers))
	}
	if got, want := servers[0].Protocol, "vmess"; got != want {
		t.Fatalf("protocol = %q, want %q", got, want)
	}
	if got, want := servers[0].Encryptions, []string{"tls", "aes-128-gcm"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("encryptions = %v, want %v", got, want)
	}
	if servers[1].DisableReason != "" {
		t.Fatalf("TLS VLESS server should not be disabled, got disable reason: %q", servers[1].DisableReason)
	}
}

func TestServerRawsToServersIncludesCanonicalTransport(t *testing.T) {
	servers := serverRawsToServers([]configure.ServerRaw{
		{ServerObj: &serverObj.V2Ray{Protocol: "vless", TLS: "tls", Net: "xhttp"}},
		{ServerObj: &serverObj.V2Ray{Protocol: "vless", TLS: "tls", Net: "httpupgrade"}},
		{ServerObj: &serverObj.V2Ray{Protocol: "vmess", TLS: "tls", Net: "RAW"}},
		{ServerObj: &serverObj.SOCKS{Protocol: "socks5", Server: "127.0.0.1", Port: 1080}},
	})
	want := []string{"xhttp", "httpupgrade", "tcp", ""}
	for i, expected := range want {
		if servers[i].Transport != expected {
			t.Fatalf("server %d transport = %q, want %q", i, servers[i].Transport, expected)
		}
	}
	encoded, err := json.Marshal(servers[3])
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), `"transport"`) {
		t.Fatalf("non-V2Ray server emitted transport: %s", encoded)
	}
}
