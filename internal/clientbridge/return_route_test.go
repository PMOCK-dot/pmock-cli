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

func TestReturnRoutePreflight(t *testing.T) {
	marker := map[string]any{"visible": map[string]string{"text": "Settings"}}
	args := map[string]any{"autoRepair": true, "replaySafe": true, "expect": marker, "outputs": []any{map[string]any{"stepId": "read", "field": "label", "equals": "Printing"}}}
	for _, bad := range []any{nil, []any{}, []any{marker, marker, marker, marker, marker}, []any{map[string]any{"visible": nil}}, []any{map[string]any{"key": "back"}}} {
		args["returnViaBack"] = bad
		if err := checkEditorSupport(context.Background(), "flow_run", args, 0, "test"); err == nil || !strings.Contains(err.Error(), "INVALID_ARGS") {
			t.Fatalf("route %v: %v", bad, err)
		}
	}
	args["returnViaBack"] = []any{marker}
	for _, kind := range []string{"", "object", "array"} {
		props := map[string]any{}
		for k, v := range map[string]string{"autoRepair": "boolean", "replaySafe": "boolean", "expect": "object", "outputs": "array", "returnViaBack": kind} {
			if v != "" {
				props[k] = map[string]string{"type": v}
			}
		}
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var q struct{ Name, Tool string }
			if json.NewDecoder(r.Body).Decode(&q) != nil || q.Name != "describe" || q.Tool != "flow_run" {
				t.Error("unexpected dispatch")
				return
			}
			data, _ := json.Marshal(map[string]any{"name": "flow_run", "inputSchema": map[string]any{"properties": props}})
			json.NewEncoder(w).Encode(map[string]any{"content": []any{map[string]any{"type": "text", "text": string(data)}}})
		}))
		err := checkEditorSupport(context.Background(), "flow_run", args, server.Listener.Addr().(*net.TCPAddr).Port, "test")
		server.Close()
		if kind == "array" {
			if err != nil {
				t.Fatal(err)
			}
		} else if err == nil || !strings.Contains(err.Error(), "EDITOR_CAPABILITY_MISMATCH") {
			t.Fatalf("kind %q: %v", kind, err)
		}
	}
}
