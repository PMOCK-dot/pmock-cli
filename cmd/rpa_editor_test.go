package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/PMOCK-dot/pmock-cli/internal/clientbridge"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalEditor(t *testing.T) {
	composeChecked := false
	requests := make(chan map[string]any, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rpa/editor/call" || r.Method != "POST" || r.Header.Get("Authorization") != "Bearer fixture" {
			t.Errorf("unexpected local request")
			w.WriteHeader(400)
			return
		}
		var req map[string]any
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
		}
		if req["name"] == "describe" && req["tool"] == "flow_compose" && len(requests) == 0 && !composeChecked {
			composeChecked = true
			json.NewEncoder(w).Encode(map[string]any{"content": []map[string]string{{"type": "text", "text": `{"name":"flow_compose","inputSchema":{"properties":{"dryRun":{"type":"boolean"},"previewId":{"type":"string"}}}}`}}})
			return
		}
		requests <- req
		fmt.Fprint(w, `{"content":[{"type":"text","text":"ok"},{"type":"image","mimeType":"image/png","data":"YQ=="}]}`)
	}))
	defer server.Close()
	file := filepath.Join(t.TempDir(), "runtime.json")
	if err := os.WriteFile(file, []byte(fmt.Sprintf(`{"port":%s,"token":"fixture"}`, strings.TrimPrefix(server.URL, "http://127.0.0.1:"))), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(clientbridge.EnvRuntime, file)
	t.Setenv(clientbridge.EnvLink, "1")
	root := &cobra.Command{Use: "pmock-cli"}
	addEditorCommands(root)
	var buf bytes.Buffer
	root.SetOut(&buf)
	root.SetArgs([]string{"rpa", "editor", "edit", "--session-id", "e7", "--json", `{"ops":[{"op":"example"}]}`})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	req := <-requests
	if req["name"] != "flow_edit" || req["arguments"].(map[string]any)["sessionId"] != "e7" || !strings.Contains(buf.String(), "YQ==") {
		t.Fatal(req, buf.String())
	}
	root.SetArgs([]string{"rpa", "editor", "compose", "--session-id", "e7", "--json", `{"module":"test","steps":[{"key":"back"}],"dryRun":true}`})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if req := <-requests; req["name"] != "flow_compose" || req["arguments"].(map[string]any)["dryRun"] != true {
		t.Fatal(req)
	}
	root.PersistentFlags().Bool("dry-run", false, "")
	buf.Reset()
	root.SetArgs([]string{"rpa", "editor", "compose", "--dry-run", "--json", `{"module":"test","steps":[{"key":"back"}]}`})
	if err := root.Execute(); err != nil || len(requests) != 0 || !strings.Contains(buf.String(), "flow_compose") {
		t.Fatal(err, buf.String())
	}
	ctx := context.Background()
	srv := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	registerEditorTools(srv)
	a, b := mcp.NewInMemoryTransports()
	ss, err := srv.Connect(ctx, a, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	client, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, b, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	call := func(name string, args map[string]any) *mcp.CallToolResult {
		res, err := client.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	result := call("pmock_rpa_screen", map[string]any{"action": "observe", "params": map[string]any{"image": true}})
	if result.IsError || len(result.Content) != 2 || string(result.Content[1].(*mcp.ImageContent).Data) != "a" {
		t.Fatal(result)
	}
	if req := <-requests; req["name"] != "screen_observe" {
		t.Fatal(req)
	}
	if call("pmock_rpa_editor", map[string]any{"action": "save", "describe": true}).IsError {
		t.Fatal("describe failed")
	}
	if req := <-requests; req["name"] != "describe" || req["tool"] != "flow_save" {
		t.Fatal(req)
	}
	if !call("pmock_rpa_editor", map[string]any{"action": "act"}).IsError {
		t.Fatal("invalid action accepted")
	}
	if call("pmock_rpa_editor", map[string]any{"action": "compose", "describe": true}).IsError {
		t.Fatal("compose describe")
	}
	if req := <-requests; req["tool"] != "flow_compose" {
		t.Fatal(req)
	}
	t.Setenv(clientbridge.EnvLink, "0")
	if !call("pmock_rpa_editor", map[string]any{"action": "edit"}).IsError || len(requests) != 0 {
		t.Fatal("unexpected local operation")
	}
}
