package sub

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestFuiServerlessDirectJSON(t *testing.T) {
	raw, err := fuiServerlessDirectJSON(fuiIranDirect, "segment")
	if err != nil {
		t.Fatalf("fuiServerlessDirectJSON: %v", err)
	}
	var cfg map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if !strings.Contains(raw, `"tls_fragment": "segment"`) {
		t.Fatalf("expected tls_fragment segment in output:\n%s", raw)
	}
	if !strings.Contains(raw, fuiCleanCFEdgeIP) {
		t.Fatalf("expected clean Cloudflare bootstrap IP %s", fuiCleanCFEdgeIP)
	}
	if !strings.Contains(raw, "fui-geosite-ir") {
		t.Fatalf("expected Iran direct rule-set when iranMode=direct")
	}
}

func TestFuiServerlessRelayJSON(t *testing.T) {
	sample := `{
		"outbounds": [
			{
				"type": "selector",
				"tag": "proxy",
				"outbounds": ["vless-cdn", "anytls-main"]
			},
			{
				"type": "vless",
				"tag": "vless-cdn",
				"server": "panel.example.com",
				"server_port": 443,
				"tls": { "enabled": true, "server_name": "panel.example.com" },
				"transport": { "type": "ws", "path": "/ws", "headers": { "Host": "panel.example.com" } }
			},
			{
				"type": "anytls",
				"tag": "anytls-main",
				"server": "203.0.113.10",
				"server_port": 8443,
				"tls": { "enabled": true, "server_name": "cdn.example.com" }
			}
		],
		"route": {
			"rules": [
				{ "action": "sniff" },
				{ "protocol": "dns", "action": "hijack-dns" }
			]
		}
	}`

	raw, err := fuiServerlessRelayJSON(sample, "record", "188.114.99.0")
	if err != nil {
		t.Fatalf("fuiServerlessRelayJSON: %v", err)
	}

	var cfg map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	outs := cfg["outbounds"].([]interface{})
	var foundFallback bool
	for _, e := range outs {
		o := e.(map[string]interface{})
		switch o["tag"] {
		case "vless-cdn":
			if o["server"] != "188.114.99.0" {
				t.Fatalf("expected CDN outbound server overridden to edge IP, got %v", o["server"])
			}
			tlsObj := o["tls"].(map[string]interface{})
			if tlsObj["fragment"] != "record" {
				t.Fatalf("expected tls.fragment=record, got %v", tlsObj["fragment"])
			}
			if tlsObj["server_name"] != "panel.example.com" {
				t.Fatalf("expected server_name preserved, got %v", tlsObj["server_name"])
			}
		case "anytls-main":
			if o["server"] != "203.0.113.10" {
				t.Fatalf("non-CDN outbound server must not be overridden, got %v", o["server"])
			}
			tlsObj := o["tls"].(map[string]interface{})
			if tlsObj["fragment"] != "record" {
				t.Fatalf("expected anytls tls.fragment=record, got %v", tlsObj["fragment"])
			}
		case fuiServerlessTag:
			foundFallback = true
		}
	}
	if !foundFallback {
		t.Fatalf("expected Direct Serverless fallback outbound to be appended")
	}
}

func TestFuiMasqueAetherLinks(t *testing.T) {
	raw := fuiMasqueAetherLinks()
	if !strings.Contains(raw, "aether://?protocol=masque&transport=h3") {
		t.Fatalf("expected HTTP/3 MASQUE aether link, got:\n%s", raw)
	}
	if !strings.Contains(raw, "aether://?protocol=masque&transport=h2") {
		t.Fatalf("expected HTTP/2 MASQUE aether link, got:\n%s", raw)
	}
}
