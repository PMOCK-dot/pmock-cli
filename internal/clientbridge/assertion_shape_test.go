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

func TestMalformedBusinessEvidenceCannotBecomePlainReplay(t *testing.T) {
	var runs atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var q struct{ Name string }
		if json.NewDecoder(r.Body).Decode(&q) != nil {
			w.WriteHeader(400)
			return
		}
		if q.Name == "flow_run" {
			runs.Add(1)
		}
		json.NewEncoder(w).Encode(EditorResult{Content: []EditorContent{{Type: "text", Text: `{"name":"flow_run","inputSchema":{"properties":{"expect":{"type":"object"},"outputs":{"type":"array"}}}}`}}})
	}))
	defer srv.Close()
	file := filepath.Join(t.TempDir(), "runtime.json")
	if err := os.WriteFile(file, []byte(fmt.Sprintf(`{"port":%d,"token":"fixture"}`, srv.Listener.Addr().(*net.TCPAddr).Port)), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(EnvRuntime, file)
	t.Setenv(EnvLink, "1")
	for _, raw := range []string{`{"expect":null}`, `{"expect":false}`, `{"expect":"done"}`, `{"outputs":null}`, `{"outputs":[null]}`, `{"outputs":[{"name":"a"},null]}`} {
		var args map[string]any
		if err := json.Unmarshal([]byte(raw), &args); err != nil {
			t.Fatal(err)
		}
		if _, err := CallEditor(context.Background(), "flow_run", args, false); err == nil || !strings.Contains(err.Error(), "INVALID_ARGS") {
			t.Errorf("%s: %v", raw, err)
		}
	}
	if runs.Load() != 0 {
		t.Fatalf("malformed checks dispatched %d replays", runs.Load())
	}
	for _, args := range []map[string]any{nil, {"expect": map[string]any{"visible": map[string]string{"text": "Done"}}}} {
		if _, err := CallEditor(context.Background(), "flow_run", args, false); err != nil {
			t.Fatal(err)
		}
	}
	if runs.Load() != 2 {
		t.Fatalf("expected two permitted replays: %d", runs.Load())
	}
}
