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

func TestPreviewCapabilityBeforeDispatch(t *testing.T) {
	for _, tool := range []string{"flow_edit", "flow_compose"} {
		for _, field := range []string{"dryRun", "previewId"} {
			for _, supported := range []bool{false, true} {
				var writes atomic.Int32
				props := map[string]any{"other": map[string]any{"type": []string{"number", "string"}}}
				if supported {
					props["dryRun"] = map[string]string{"type": "boolean"}
					props["previewId"] = map[string]string{"type": "string"}
				}
				body, _ := json.Marshal(map[string]any{"name": tool, "inputSchema": map[string]any{"properties": props}})
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					var req struct {
						Name, Tool string
						Arguments  json.RawMessage
					}
					json.NewDecoder(r.Body).Decode(&req)
					if req.Name != "describe" || req.Tool != tool || req.Arguments != nil {
						writes.Add(1)
					}
					json.NewEncoder(w).Encode(map[string]any{"content": []map[string]string{{"type": "text", "text": string(body)}}})
				}))
				params := map[string]any{field: map[string]any{"dryRun": true, "previewId": "preview"}[field], "ops": []any{"private"}}
				if tool == "flow_compose" {
					delete(params, "ops")
					params["module"] = "private"
					params["steps"] = []any{map[string]any{"key": "back"}}
				}
				err := checkEditorSupport(context.Background(), tool, params, server.Listener.Addr().(*net.TCPAddr).Port, "test")
				server.Close()
				if writes.Load() != 0 || (supported && err != nil) || (!supported && (err == nil || !strings.Contains(err.Error(), "EDITOR_CAPABILITY_MISMATCH"))) {
					t.Errorf("%s %s supported=%t writes=%d err=%v", tool, field, supported, writes.Load(), err)
				}
			}
		}
	}
}
