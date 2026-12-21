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

func TestBoundedRepairCapability(t *testing.T) {
	for _, missing := range []string{"autoRepair", "replaySafe", ""} {
		t.Run("missing_"+missing, func(t *testing.T) {
			props := map[string]any{"autoRepair": map[string]string{"type": "boolean"}, "replaySafe": map[string]string{"type": "boolean"}, "expect": map[string]string{"type": "object"}}
			delete(props, missing)
			schema, _ := json.Marshal(map[string]any{"name": "flow_run", "inputSchema": map[string]any{"properties": props}})
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var request struct {
					Name string
					Tool string
				}
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request.Name != "describe" || request.Tool != "flow_run" {
					t.Errorf("expected only flow_run discovery, got %+v: %v", request, err)
					http.Error(w, "unexpected dispatch", 400)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				content := []any{map[string]any{"type": "text", "text": string(schema)}}
				json.NewEncoder(w).Encode(map[string]any{"content": content})
			}))
			defer server.Close()
			err := checkEditorSupport(context.Background(), "flow_run", map[string]any{"autoRepair": true, "replaySafe": true, "expect": map[string]any{"visible": true}}, server.Listener.Addr().(*net.TCPAddr).Port, "test")
			if missing == "" && err != nil {
				t.Fatal(err)
			}
			if missing != "" && (err == nil || !strings.Contains(err.Error(), "EDITOR_CAPABILITY_MISMATCH")) {
				t.Fatalf("unsupported repair: %v", err)
			}
		})
	}
}

func TestIncompleteRepairRejectedBeforeDiscovery(t *testing.T) {
	for _, args := range []map[string]any{{"autoRepair": true}, {"replaySafe": true}, {"autoRepair": true, "replaySafe": true, "expect": true, "verificationId": "run1"}} {
		if err := checkEditorSupport(context.Background(), "flow_run", args, 0, ""); err == nil || !strings.Contains(err.Error(), "INVALID_ARGS") {
			t.Fatalf("unexpected result: %v", err)
		}
	}
}
