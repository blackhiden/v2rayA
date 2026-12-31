package v2ray

import (
	"encoding/json"
	"strconv"
	"testing"

	"github.com/v2rayA/v2rayA/db/configure"
)

func TestSetAPISetsListenAndNoAPIInbound(t *testing.T) {
	tmpl := baseTemplate(t, configure.NewSetting())
	port, err := tmpl.SetAPI(nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tmpl.Close() })
	if tmpl.API == nil {
		t.Fatal("API is nil")
	}
	wantListen := "127.0.0.1:" + strconv.Itoa(port)
	if tmpl.API.Listen != wantListen {
		t.Fatalf("API listen = %q, want %q", tmpl.API.Listen, wantListen)
	}
	for _, ib := range tmpl.Inbounds {
		if ib.Tag == "api-in" {
			t.Fatalf("unexpected api-in inbound: %+v", ib)
		}
	}
	var config struct {
		API struct {
			Listen string `json:"listen"`
		} `json:"api"`
	}
	if err := json.Unmarshal(tmpl.ToConfigBytes(), &config); err != nil {
		t.Fatal(err)
	}
	if config.API.Listen != wantListen {
		t.Fatalf("serialized API listen = %q, want %q", config.API.Listen, wantListen)
	}
}
