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
	"strings"
	"sync/atomic"
	"testing"
)

// A missing outputs key intentionally permits plain execution. An explicitly
// empty list must never turn an asserted replay into a plain run.
func TestReplayOutputCardinalityAtDispatch(t *testing.T) {
	var tools map[string]json.RawMessage
	if err := json.Unmarshal(editorSchemas, &tools); err != nil {
		t.Fatal(err)
	}
	var probes, runs atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			Name, Tool string
			Arguments  struct {
				Outputs []map[string]any `json:"outputs"`
			}
		}
		if json.NewDecoder(r.Body).Decode(&q) != nil {
			w.WriteHeader(400)
			return
		}
		text := "ok"
		switch q.Name {
		case "describe":
			probes.Add(1)
			text = string(tools[q.Tool])
		case "flow_run":
			runs.Add(1)
			text = fmt.Sprint(len(q.Arguments.Outputs))
		default:
			w.WriteHeader(400)
			return
		}
		json.NewEncoder(w).Encode(EditorResult{Content: []EditorContent{{Type: "text", Text: text}}})
	}))
	defer srv.Close()
	file := filepath.Join(t.TempDir(), "runtime.json")
	if err := os.WriteFile(file, []byte(fmt.Sprintf(`{"port":%d,"token":"fixture"}`, srv.Listener.Addr().(*net.TCPAddr).Port)), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(EnvRuntime, file)
	t.Setenv(EnvLink, "1")
	for _, n := range []int{0, 33, 1, 32} {
		checks := make([]map[string]any, n)
		for i := range checks {
			checks[i] = map[string]any{"stepId": fmt.Sprintf("step%d", i), "field": "rows", "exactItems": 0}
		}
		before, lookups := runs.Load(), probes.Load()
		result, err := CallEditor(context.Background(), "flow_run", map[string]any{"outputs": checks}, false)
		if n == 0 || n == 33 {
			if err == nil || !strings.Contains(err.Error(), "INVALID_ARGS") || runs.Load() != before || probes.Load() != lookups {
				t.Errorf("count=%d probes=%d dispatched=%d err=%v", n, probes.Load()-lookups, runs.Load()-before, err)
			}
		} else if err != nil || runs.Load() != before+1 || len(result.Content) != 1 || result.Content[0].Text != fmt.Sprint(n) {
			t.Errorf("count=%d not forwarded intact: %v", n, err)
		}
	}
}
