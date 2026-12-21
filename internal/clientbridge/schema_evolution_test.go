package clientbridge

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEditorSchemaEvolution(t *testing.T) {
	for _, tool := range []string{"flow_run", "session_info", "flow_edit", "flow_compose", "screen_act", "screen_observe"} {
		for _, bad := range []bool{false, true} {
			field := map[string]string{"flow_run": "expect", "session_info": "verificationId", "flow_edit": "dryRun", "flow_compose": "previewId", "screen_act": "requireUnique", "screen_observe": "listProbe"}[tool]
			args := map[string]any{"expect": map[string]any{"visible": map[string]string{"text": "OK"}}, "verificationId": "v", "dryRun": true, "previewId": "p", "requireUnique": true, "listProbe": map[string]any{}}
			types := map[string]string{"expect": "object", "verificationId": "string", "dryRun": "boolean", "previewId": "string", "requireUnique": "boolean", "listProbe": "object"}
			props := map[string]any{}
			for key, typ := range types {
				props[key] = map[string]any{"type": []string{typ, "null"}}
			}
			if !bad {
				props[field] = map[string]string{"type": types[field]}
			}
			schema, _ := json.Marshal(map[string]any{"name": tool, "inputSchema": map[string]any{"properties": props}})
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req map[string]any
				if json.NewDecoder(r.Body).Decode(&req) != nil || req["name"] != "describe" || req["tool"] != tool || len(req) != 2 {
					t.Error("unexpected dispatch")
				}
				json.NewEncoder(w).Encode(map[string]any{"content": []map[string]string{{"type": "text", "text": string(schema)}}})
			}))
			err := checkEditorSupport(context.Background(), tool, map[string]any{field: args[field]}, server.Listener.Addr().(*net.TCPAddr).Port, "test")
			server.Close()
			if !bad && err != nil || bad && (err == nil || !strings.HasPrefix(err.Error(), "EDITOR_CAPABILITY_MISMATCH")) {
				t.Errorf("tool=%s incompatible=%v err=%v", tool, bad, err)
			}
		}
	}
}
