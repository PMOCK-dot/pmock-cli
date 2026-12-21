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

func TestEditorReconnectAfterOfflineDescription(t *testing.T) {
	file := filepath.Join(t.TempDir(), "runtime.json")
	t.Setenv(EnvRuntime, file)
	t.Setenv(EnvLink, "1")
	t.Cleanup(invalidateCache)
	const legacy = `{"name":"flow_edit","inputSchema":{"properties":{"ops":{"type":"array"}}}}`
	var writes, probes atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			Name, Tool string
			Arguments  json.RawMessage
		}
		if json.NewDecoder(r.Body).Decode(&q) != nil || q.Name != "describe" || q.Tool != "flow_edit" || q.Arguments != nil {
			writes.Add(1)
			w.WriteHeader(400)
			return
		}
		if probes.Add(1) > 2 {
			w.WriteHeader(405)
			return
		}
		json.NewEncoder(w).Encode(EditorResult{Content: []EditorContent{{Type: "text", Text: legacy}}})
	}))
	defer srv.Close()
	ctx := context.Background()
	doc, err := CallEditor(ctx, "flow_edit", nil, true)
	if err != nil || len(doc.Content) != 1 || !strings.Contains(doc.Content[0].Text, "cli_snapshot") {
		t.Fatalf("offline: %v", err)
	}
	if err := os.WriteFile(file, []byte(fmt.Sprintf(`{"port":%d,"token":"fixture"}`, srv.Listener.Addr().(*net.TCPAddr).Port)), 0600); err != nil {
		t.Fatal(err)
	}
	doc, err = CallEditor(ctx, "flow_edit", nil, true)
	if err != nil || len(doc.Content) != 1 || doc.Content[0].Text != legacy {
		t.Fatalf("fresh runtime not observed: probes=%d err=%v", probes.Load(), err)
	}
	_, err = CallEditor(ctx, "flow_edit", map[string]any{"dryRun": true, "ops": []any{"fixture"}}, false)
	if err == nil || !strings.Contains(err.Error(), "EDITOR_CAPABILITY_MISMATCH") {
		t.Fatalf("expected legacy preview rejection: %v", err)
	}
	doc, err = CallEditor(ctx, "flow_edit", nil, true)
	if err == nil || len(doc.Content) != 0 || probes.Load() != 3 || writes.Load() != 0 {
		t.Fatalf("unexpected fallback or dispatch: probes=%d writes=%d err=%v", probes.Load(), writes.Load(), err)
	}
}
