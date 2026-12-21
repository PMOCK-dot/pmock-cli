package clientbridge

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestActionReceiptRequiresBothCapabilities(t *testing.T) {
	for _, missing := range []string{"screen_act", "session_info", ""} {
		var mu sync.Mutex
		var seen []string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				Name, Tool string
				Arguments  json.RawMessage
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name != "describe" || req.Arguments != nil {
				t.Error("unexpected dispatch")
			}
			mu.Lock()
			seen = append(seen, req.Tool)
			mu.Unlock()
			props := map[string]any{}
			if req.Tool != missing {
				props["actionId"] = map[string]string{"type": "string"}
			}
			schema, _ := json.Marshal(map[string]any{"name": req.Tool, "inputSchema": map[string]any{"properties": props}})
			json.NewEncoder(w).Encode(map[string]any{"content": []map[string]string{{"type": "text", "text": string(schema)}}})
		}))
		err := checkEditorSupport(context.Background(), "screen_act", map[string]any{"actionId": "once", "text": "private"}, server.Listener.Addr().(*net.TCPAddr).Port, "test")
		server.Close()
		mu.Lock()
		got := strings.Join(seen, ",")
		mu.Unlock()
		want := "screen_act,session_info"
		if missing == "screen_act" {
			want = "screen_act"
		}
		if got != want || (missing == "" && err != nil) || (missing != "" && (err == nil || !strings.HasPrefix(err.Error(), "EDITOR_CAPABILITY_MISMATCH"))) {
			t.Errorf("missing=%s seen=%s err=%v", missing, got, err)
		}
	}
}
