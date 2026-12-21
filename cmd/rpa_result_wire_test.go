package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/PMOCK-dot/pmock-cli/internal/clientbridge"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestPackagedRowLookup(t *testing.T) {
	if testing.Short() {
		t.Skip("builds CLI and starts stdio MCP")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	dir := t.TempDir()
	bin := filepath.Join(dir, "pmock-cli")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	build := exec.CommandContext(ctx, "go", "build", "-o", bin, ".")
	build.Dir = ".."
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %s %v", out, err)
	}
	type row struct {
		ID   string `json:"id"`
		Code string `json:"code"`
	}
	rows := []row{{"1900000000000000123", "00000123"}, {"1900000000000000124", "00000124"}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			Name      string
			Arguments map[string]any
		}
		if json.NewDecoder(r.Body).Decode(&q) != nil || q.Name != "flow_get" {
			http.Error(w, "unexpected operation", 400)
			return
		}
		answer := rows
		if id, ok := q.Arguments["id"]; ok {
			answer = nil
			for _, item := range rows {
				if item.ID == id {
					answer = []row{item}
				}
			}
		}
		text, _ := json.Marshal(answer)
		json.NewEncoder(w).Encode(clientbridge.EditorResult{Content: []clientbridge.EditorContent{{Type: "text", Text: string(text)}}})
	}))
	defer srv.Close()
	fixture := filepath.Join(dir, "runtime.json")
	if err := os.WriteFile(fixture, []byte(fmt.Sprintf(`{"port":%d,"token":"fixture"}`, srv.Listener.Addr().(*net.TCPAddr).Port)), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(clientbridge.EnvLink, "1")
	t.Setenv(clientbridge.EnvRuntime, fixture)
	process := exec.CommandContext(ctx, bin, "mcp")
	process.Dir = dir
	client := mcp.NewClient(&mcp.Implementation{Name: "row-test", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: process}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	for _, transport := range []string{"cli", "mcp"} {
		t.Run(transport, func(t *testing.T) {
			lookup := func(params map[string]any) []row {
				t.Helper()
				var text string
				if transport == "cli" {
					raw, _ := json.Marshal(params)
					command := exec.CommandContext(ctx, bin, "rpa", "editor", "get", "--json", string(raw))
					command.Dir = dir
					out, err := command.CombinedOutput()
					if err != nil {
						t.Fatalf("CLI %v: %.300s", err, out)
					}
					var response clientbridge.EditorResult
					if err := json.Unmarshal(out, &response); err != nil || len(response.Content) != 1 {
						t.Fatalf("CLI result: %.300s", out)
					}
					text = response.Content[0].Text
				} else {
					result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "pmock_rpa_editor", Arguments: map[string]any{"action": "get", "params": params}})
					if err != nil {
						t.Fatal(err)
					}
					text = resultText(t, result)
					if result.IsError {
						t.Fatal(text)
					}
				}
				var got []row
				if err := json.Unmarshal([]byte(text), &got); err != nil {
					t.Fatal(err)
				}
				return got
			}
			// Fixture-only lookup contract: use the ID returned through each transport.
			list := lookup(map[string]any{})
			if len(list) != len(rows) {
				t.Fatalf("unexpected list %v", list)
			}
			for i, item := range list {
				detail := lookup(map[string]any{"id": item.ID})
				if item != rows[i] || len(detail) != 1 || detail[0] != rows[i] {
					t.Fatalf("row %d: %v -> %v", i, item, detail)
				}
			}
		})
	}
}
