package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/PMOCK-dot/pmock-cli/internal/clientbridge"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
)

func TestLocalEditorActionReceipt(t *testing.T) {
	var mu sync.Mutex
	var requests []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/rpa/editor/call" {
			t.Errorf("unexpected endpoint %s", r.URL.Path)
			http.Error(w, "bad endpoint", 400)
			return
		}
		var req map[string]any
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			http.Error(w, "bad request", 400)
			return
		}
		if req["name"] == "describe" {
			if (req["tool"] != "screen_act" && req["tool"] != "session_info") || len(req) != 2 {
				t.Error("unexpected capability probe")
			}
			schema, _ := json.Marshal(map[string]any{"name": req["tool"], "inputSchema": map[string]any{"properties": map[string]any{"actionId": map[string]string{"type": "string"}, "other": map[string]any{"type": []string{"number", "string"}}}}})
			json.NewEncoder(w).Encode(map[string]any{"content": []map[string]string{{"type": "text", "text": string(schema)}}})
			return
		}
		mu.Lock()
		requests = append(requests, req)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"isError":true,"content":[{"type":"text","text":"REVIEW_REQUIRED"}]}`)
	}))
	defer server.Close()
	file := filepath.Join(t.TempDir(), "runtime.json")
	if err := os.WriteFile(file, []byte(fmt.Sprintf(`{"port":%s,"token":"fixture"}`, strings.TrimPrefix(server.URL, "http://127.0.0.1:"))), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(clientbridge.EnvRuntime, file)
	t.Setenv(clientbridge.EnvLink, "1")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	srv := mcp.NewServer(&mcp.Implementation{Name: "fixture", Version: "1"}, nil)
	registerEditorTools(srv)
	a, b := mcp.NewInMemoryTransports()
	ss, err := srv.Connect(ctx, a, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	client, err := mcp.NewClient(&mcp.Implementation{Name: "fixture", Version: "1"}, nil).Connect(ctx, b, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	for _, tc := range []struct{ group, action, op, payload string }{
		{"screen", "act", "screen_act", `{"actionId":"a-42","action":"tap","target":{"ref":"r3987212345678901"},"observe":false,"record":false}`},
		{"editor", "info", "session_info", `{"actionId":"a-42"}`},
	} {
		var params map[string]any
		if err := json.Unmarshal([]byte(tc.payload), &params); err != nil {
			t.Fatal(err)
		}
		params["sessionId"] = "e7"
		want := map[string]any{"name": tc.op, "arguments": params}
		check := func(label string) {
			mu.Lock()
			defer mu.Unlock()
			if len(requests) != 1 || !reflect.DeepEqual(requests[0], want) {
				t.Fatalf("%s: expected one %v, got %v", label, want, requests)
			}
			requests = nil
		}
		root := &cobra.Command{Use: "pmock-cli", SilenceUsage: true, SilenceErrors: true}
		addEditorCommands(root)
		var out bytes.Buffer
		root.SetOut(&out)
		root.SetErr(&out)
		root.SetArgs([]string{"rpa", tc.group, tc.action, "--session-id", "e7", "--json", tc.payload})
		err := root.ExecuteContext(ctx)
		if !strings.Contains(fmt.Sprint(err)+out.String(), "REVIEW_REQUIRED") {
			t.Fatalf("CLI %s: %v %s", tc.op, err, out.String())
		}
		check("CLI")
		res, err := client.CallTool(ctx, &mcp.CallToolParams{Name: "pmock_rpa_" + tc.group, Arguments: map[string]any{"action": tc.action, "params": params}})
		if err != nil || !res.IsError || len(res.Content) != 1 {
			t.Fatalf("MCP %s: %v %+v", tc.op, err, res)
		}
		text, ok := res.Content[0].(*mcp.TextContent)
		if !ok || !strings.Contains(text.Text, "REVIEW_REQUIRED") {
			t.Fatalf("MCP lost status: %+v", res.Content)
		}
		check("MCP")
	}
}
