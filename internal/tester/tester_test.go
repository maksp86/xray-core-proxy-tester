package tester

import (
	"encoding/json"
	"testing"
)

func TestBuildConfigDisablesMuxByDefault(t *testing.T) {
	configJSON, err := buildConfig(json.RawMessage(`{
		"protocol": "vless",
		"tag": "direct",
		"settings": {
			"address": "127.0.0.1",
			"port": 443,
			"id": "d19768cb-2891-4c3c-b45d-863f8fd64b6d",
			"encryption": "none",
			"multiplex": {
				"maxInnerConns": 8,
				"xudpMaxInnerConns": 4
			}
		},
		"mux": {
			"enabled": true,
			"concurrency": 8,
			"xudpConcurrency": 4
		}
	}`), false)
	if err != nil {
		t.Fatalf("buildConfig failed: %v", err)
	}

	outbound := firstOutbound(t, configJSON)
	if _, ok := outbound["mux"]; ok {
		t.Fatalf("legacy mux is still present in outbound: %v", outbound["mux"])
	}
	settings := outbound["settings"].(map[string]any)
	if _, ok := settings["multiplex"]; ok {
		t.Fatalf("settings.multiplex is still present: %v", settings["multiplex"])
	}
}

func TestBuildConfigPreservesMuxWhenAllowed(t *testing.T) {
	configJSON, err := buildConfig(json.RawMessage(`{
		"protocol": "vless",
		"tag": "direct",
		"settings": {
			"address": "127.0.0.1",
			"port": 443,
			"id": "d19768cb-2891-4c3c-b45d-863f8fd64b6d",
			"encryption": "none",
			"multiplex": {
				"maxInnerConns": 8
			}
		}
	}`), true)
	if err != nil {
		t.Fatalf("buildConfig failed: %v", err)
	}

	outbound := firstOutbound(t, configJSON)
	settings := outbound["settings"].(map[string]any)
	multiplex := settings["multiplex"].(map[string]any)
	if got := int(multiplex["maxInnerConns"].(float64)); got != 8 {
		t.Fatalf("multiplex.maxInnerConns = %d, want 8", got)
	}
}

func TestBuildConfigReturnsErrorOnInvalidVLESSEncryption(t *testing.T) {
	_, err := buildConfig(json.RawMessage(`{
		"tag": "bad-vless",
		"protocol": "vless",
		"settings": {
			"address": "86.104.74.157",
			"port": 509,
			"id": "3aaf0a8b-9a70-4cf0-9f3f-8eb7ccd3fb63",
			"encryption": "mlkem768x25519plus.native.0rtt..."
		},
		"streamSettings": {
			"network": "ws",
			"wsSettings": {
				"path": "/api",
				"headers": {}
			}
		}
	}`), false)
	if err == nil {
		t.Fatal("buildConfig succeeded, want error")
	}
}

func firstOutbound(t *testing.T, configJSON []byte) map[string]any {
	t.Helper()

	var config struct {
		Outbounds []map[string]any `json:"outbounds"`
	}
	if err := json.Unmarshal(configJSON, &config); err != nil {
		t.Fatalf("decode generated config: %v", err)
	}
	if len(config.Outbounds) != 1 {
		t.Fatalf("outbounds length = %d, want 1", len(config.Outbounds))
	}
	return config.Outbounds[0]
}
