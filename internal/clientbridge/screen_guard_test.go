package clientbridge

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestScreenGuardsCannotBeSilentlyIgnored(t *testing.T) {
	for _, guard := range []string{"guardProgress", "requireUnique", "expect"} {
		for _, tracked := range []bool{false, true} {
			for _, supported := range []bool{false, true} {
				var probes atomic.Int32
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					var req struct {
						Name, Tool string
						Arguments  json.RawMessage
					}
					if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name != "describe" || req.Arguments != nil {
						t.Error("unexpected dispatch")
					}
					probes.Add(1)
					props := map[string]any{"actionId": map[string]string{"type": "string"}, "target": map[string]any{"type": []string{"string", "object"}}}
					if supported && req.Tool == "screen_act" {
						typ := "boolean"
						if guard == "expect" {
							typ = "object"
						}
						props[guard] = map[string]string{"type": typ}
					}
					schema, _ := json.Marshal(map[string]any{"name": req.Tool, "inputSchema": map[string]any{"properties": props}})
					json.NewEncoder(w).Encode(map[string]any{"content": []map[string]string{{"type": "text", "text": string(schema)}}})
				}))
				params := map[string]any{guard: true, "action": "tap"}
				if guard == "expect" {
					params[guard] = map[string]any{"visible": map[string]string{"text": "Done"}}
				}
				if tracked {
					params["actionId"] = "one"
				}
				err := checkEditorSupport(context.Background(), "screen_act", params, server.Listener.Addr().(*net.TCPAddr).Port, "test")
				server.Close()
				want := int32(1)
				if tracked && supported {
					want = 2
				}
				if probes.Load() != want || (supported && err != nil) || (!supported && (err == nil || !strings.HasPrefix(err.Error(), "EDITOR_CAPABILITY_MISMATCH"))) {
					t.Errorf("guard=%s tracked=%v supported=%v probes=%d err=%v", guard, tracked, supported, probes.Load(), err)
				}
			}
		}
	}
}
