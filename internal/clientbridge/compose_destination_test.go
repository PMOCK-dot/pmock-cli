package clientbridge

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func TestComposeDestinationBeforeDispatch(t *testing.T) {
	for _, tc := range []struct {
		field       string
		value, decl any
		allowed     bool
	}{
		{"after", "decision", nil, false}, {"after", "decision", "string", true},
		{"inlineMain", true, nil, false}, {"inlineMain", true, "boolean", true},
		{"branch", "else", nil, false}, {"branch", "else", "number", false}, {"branch", "else", "string", true},
		{"branch", float64(1), "string", false}, {"branch", float64(1), "number", true},
		{"branch", float64(1), []string{"string", "number"}, true}, {"branch", "else", []string{"string", "number"}, true},
	} {
		t.Run(fmt.Sprint(tc.field, tc.value, tc.decl), func(t *testing.T) {
			props := map[string]any{"after": map[string]string{"type": "string"}, "dryRun": map[string]string{"type": "boolean"}}
			if tc.decl == nil {
				delete(props, tc.field)
			} else {
				props[tc.field] = map[string]any{"type": tc.decl}
			}
			raw, err := json.Marshal(map[string]any{"name": "flow_compose", "inputSchema": map[string]any{"properties": props}})
			if err != nil {
				t.Fatal(err)
			}
			args := map[string]any{"module": "search", "steps": []any{map[string]any{"key": "back"}}, tc.field: tc.value}
			if tc.field == "branch" {
				args["after"] = "decision"
				args["dryRun"] = true
			}
			var mu sync.Mutex
			var writes []map[string]any
			probes := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var q struct {
					Name, Tool string
					Arguments  map[string]any
				}
				if json.NewDecoder(r.Body).Decode(&q) != nil {
					w.WriteHeader(400)
					return
				}
				mu.Lock()
				defer mu.Unlock()
				text := "accepted"
				switch {
				case q.Name == "describe" && q.Tool == "flow_compose" && q.Arguments == nil:
					probes++
					text = string(raw)
				case q.Name == "flow_compose":
					writes = append(writes, q.Arguments)
				default:
					w.WriteHeader(400)
					return
				}
				json.NewEncoder(w).Encode(EditorResult{Content: []EditorContent{{Type: "text", Text: text}}})
			}))
			defer server.Close()
			file := filepath.Join(t.TempDir(), "runtime.json")
			if err := os.WriteFile(file, []byte(fmt.Sprintf(`{"port":%d,"token":"fixture"}`, server.Listener.Addr().(*net.TCPAddr).Port)), 0600); err != nil {
				t.Fatal(err)
			}
			t.Setenv(EnvRuntime, file)
			t.Setenv(EnvLink, "1")
			_, err = CallEditor(context.Background(), "flow_compose", args, false)
			mu.Lock()
			defer mu.Unlock()
			if tc.allowed {
				if err != nil || len(writes) != 1 || !reflect.DeepEqual(writes[0], args) {
					t.Errorf("supported destination not preserved: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), "EDITOR_CAPABILITY_MISMATCH") || len(writes) != 0 {
				t.Errorf("unverified destination dispatched=%d err=%v", len(writes), err)
			}
			if probes != 1 {
				t.Errorf("expected one shared probe, got %d", probes)
			}
		})
	}
}

func TestInvalidComposeBranchRejectedLocally(t *testing.T) {
	for _, index := range []any{0, float64(0), -1, 1.5, nil, true, json.Number("0"), "0", " 00 "} {
		err := checkEditorSupport(context.Background(), "flow_compose", map[string]any{"after": "decision", "branch": index}, 0, "fixture")
		if err == nil || !strings.Contains(err.Error(), "INVALID_ARGS") {
			t.Errorf("branch %v: expected local rejection, got %v", index, err)
		}
	}
}
