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

func TestTaskScopedEditorRejectsLegacySchema(t *testing.T) {
	for _, name := range []string{"flow_edit", "flow_compose", "session_info", "flow_run"} {
		t.Run(name, func(t *testing.T) {
			var probes atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				n := probes.Add(1)
				tool := name
				fields := map[string]any{"verificationId": map[string]string{"type": "string"}, "expect": map[string]string{"type": "object"}}
				if name == "flow_run" {
					if n == 1 {
						fields["authoringId"] = map[string]string{"type": "string"}
					} else {
						tool = "session_info"
					}
				}
				var request struct{ Name, Tool string }
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request.Name != "describe" || request.Tool != tool {
					t.Errorf("expected only discovery for %s, got %+v: %v", tool, request, err)
					http.Error(w, "unexpected request", 400)
					return
				}
				schema, _ := json.Marshal(map[string]any{"name": tool, "inputSchema": map[string]any{"properties": fields}})
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(map[string]any{"content": []map[string]string{{"type": "text", "text": string(schema)}}})
			}))
			defer server.Close()
			port := server.Listener.Addr().(*net.TCPAddr).Port
			params := map[string]any{"authoringId": "taskA"}
			want := int32(1)
			if name == "flow_run" {
				params["verificationId"] = "verifyA"
				params["expect"] = map[string]any{}
				want = 2
			}
			err := checkEditorSupport(context.Background(), name, params, port, "test")
			if err == nil || !strings.Contains(err.Error(), "EDITOR_CAPABILITY_MISMATCH") || probes.Load() != want {
				t.Fatalf("probes=%d err=%v", probes.Load(), err)
			}
		})
	}
}
