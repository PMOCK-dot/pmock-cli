package clientbridge

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"sync"
	"testing"
)

// Run via scripts/rpa-run-contract.mjs in the desktop repo.
func TestDesktopRunContract(t *testing.T) {
	raw := os.Getenv("PMOCK_TEST_RUN_SCHEMA")
	if raw == "" {
		t.Skip("desktop declaration not supplied")
	}
	for _, legacy := range []bool{false, true} {
		name := "current"
		if legacy {
			name = "legacy"
		}
		t.Run(name, func(t *testing.T) {
			var tool map[string]any
			if err := json.Unmarshal([]byte(raw), &tool); err != nil {
				t.Fatal(err)
			}
			if legacy {
				props := tool["inputSchema"].(map[string]any)["properties"].(map[string]any)
				delete(props, "autoRepair")
				delete(props, "replaySafe")
			}
			schema, err := json.Marshal(tool)
			if err != nil {
				t.Fatal(err)
			}
			var mu sync.Mutex
			var calls []string
			args := map[string]any{"autoRepair": true, "replaySafe": true, "expect": map[string]any{"visible": map[string]any{"desc": "Finished"}}}
			const reply = `{"status":"verified","repairs":1}`
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req struct {
					Name, Tool string
					Arguments  map[string]any
				}
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Error(err)
					http.Error(w, "invalid", 400)
					return
				}
				mu.Lock()
				calls = append(calls, req.Name)
				mu.Unlock()
				msg := string(schema)
				switch req.Name {
				case "describe":
					if req.Tool != "flow_run" {
						t.Errorf("wrong tool %q", req.Tool)
					}
				case "flow_run":
					if legacy || !reflect.DeepEqual(req.Arguments, args) {
						t.Errorf("unexpected replay: %+v", req.Name)
					}
					msg = reply
				default:
					t.Errorf("unexpected operation %q", req.Name)
				}
				json.NewEncoder(w).Encode(EditorResult{Content: []EditorContent{{Type: "text", Text: msg}}})
			}))
			defer server.Close()
			port := server.Listener.Addr().(*net.TCPAddr).Port
			ctx := context.Background()
			err = checkEditorSupport(ctx, "flow_run", args, port, "fixture")
			if err == nil {
				result, e := sendEditor(ctx, "flow_run", args, false, port, "fixture")
				if e != nil || result.IsError || len(result.Content) != 1 || result.Content[0].Text != reply {
					t.Fatalf("reply: %+v %v", result, e)
				}
			}
			mu.Lock()
			defer mu.Unlock()
			expected := []string{"describe", "flow_run"}
			if legacy {
				expected = expected[:1]
			}
			if (err != nil) != legacy || !reflect.DeepEqual(calls, expected) {
				t.Fatalf("requests %v, error %v", calls, err)
			}
		})
	}
}
