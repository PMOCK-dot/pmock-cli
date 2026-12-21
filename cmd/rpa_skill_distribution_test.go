package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Start the packaged server away from the checkout: serving files from the
// working directory would otherwise mask missing or outdated embedded docs.
func TestPackagedRPAAuthoringDocs(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the CLI and starts its stdio MCP server")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	name := "pmock-cli"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	bin := filepath.Join(t.TempDir(), name)
	build := exec.CommandContext(ctx, "go", "build", "-o", bin, ".")
	build.Dir = ".."
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v: %s", err, output)
	}
	cmd := exec.CommandContext(ctx, bin, "mcp")
	cmd.Dir = t.TempDir()
	client := mcp.NewClient(&mcp.Implementation{Name: "rpa-skill-test", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: cmd}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	// Pass raw JSON through the built transports: marshaling float64 fixtures
	// here would erase the precision loss before the server could detect it.
	t.Run("number-wire", func(t *testing.T) {
		for _, value := range []string{"1.0000000000000001", "0.99999999999999999", "-9007199254740990.9", "10000000000000001e-16", "1e-400", "1e-999999999999999"} {
			raw := `{"dryRun":true,"steps":[{"branch":` + value + `}]}`
			cli := exec.CommandContext(ctx, bin, "rpa", "editor", "compose", "--dry-run", "--json", raw)
			cli.Dir = t.TempDir()
			output, err := cli.CombinedOutput()
			if err == nil || !strings.Contains(string(output), "fraction rounded") {
				t.Errorf("CLI precision rejection missing for %s: %.160s", value, output)
			}
			args := json.RawMessage(`{"action":"compose","describe":true,"params":` + raw + `}`)
			res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "pmock_rpa_editor", Arguments: args})
			if err != nil {
				t.Fatal(err)
			}
			if !res.IsError || !strings.Contains(resultText(t, res), "fraction rounded") {
				t.Errorf("MCP precision rejection missing for %s: %.160s", value, resultText(t, res))
			}
		}
	})

	for _, tc := range []struct{ query, file string }{
		{"pmock-rpa-scripting", "SKILL.md"},
		{"pmock-rpa-scripting flow-protocol", "references/flow-protocol.md"},
	} {
		t.Run(tc.file, func(t *testing.T) {
			src, err := os.ReadFile(filepath.Join("..", "skills", "pmock-rpa-scripting", tc.file))
			if err != nil {
				t.Fatal(err)
			}
			res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "pmock_docs", Arguments: map[string]any{"command": tc.query}})
			if err != nil {
				t.Fatal(err)
			}
			if res.IsError {
				t.Fatalf("pmock_docs rejected %q", tc.query)
			}
			normalize := func(s string) string { return strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n")) }
			got, want := normalize(resultText(t, res)), normalize(string(src))
			if want == "" || got != want {
				t.Fatalf("embedded %s differs from source: got %d bytes, want %d", tc.file, len(got), len(want))
			}
			call := func(suffix string) string {
				r, e := session.CallTool(ctx, &mcp.CallToolParams{Name: "pmock_docs", Arguments: map[string]any{"command": tc.query + " " + suffix}})
				if e != nil || r.IsError {
					t.Fatalf("read %s: %v", suffix, e)
				}
				return resultText(t, r)
			}
			var count int
			catalog := call("catalog")
			if _, err := fmt.Sscanf(catalog, "Pages: %d", &count); err != nil || count < 2 || !strings.Contains(catalog, "回放中断后先核实动作结果") {
				t.Fatalf("invalid catalog %q", catalog)
			}
			var joined strings.Builder
			for i := 1; i <= count; i++ {
				page := call(fmt.Sprintf("page-%d", i))
				if len([]rune(page)) > 2400 || page == "" {
					t.Fatalf("invalid page %d", i)
				}
				joined.WriteString(page)
			}
			if tc.file == "SKILL.md" {
				var expected strings.Builder
				for _, title := range []string{"连接与调用", "硬约束", "工作顺序", "稳定性与安全", "回放中断后先核实动作结果"} {
					heading := "## " + title + "\n"
					_, tail, found := strings.Cut(strings.ReplaceAll(got, "\r\n", "\n"), heading)
					if !found {
						t.Fatalf("missing %s", title)
					}
					body, _, _ := strings.Cut(tail, "\n##")
					expected.WriteString(heading + body)
					if len(body) < len(tail) {
						expected.WriteByte('\n')
					}
				}
				var core strings.Builder
				for n := 1; n <= count; n++ {
					page := call(fmt.Sprintf("core-%d", n))
					header, body, ok := strings.Cut(page, "\n")
					var index, total int
					if _, err := fmt.Sscanf(header, "Core %d/%d", &index, &total); !ok || err != nil || index != n || total < n || len([]rune(page)) > 2400 {
						t.Fatalf("bad core header %q", header)
					}
					core.WriteString(body)
					if n == total {
						t.Logf("%d core pages, %d runes", n, len([]rune(core.String())))
						break
					}
				}
				if strings.ReplaceAll(core.String(), "\r\n", "\n") != expected.String() {
					t.Fatal("mandatory instructions missing, reordered or padded")
				}
			}
			if joined.String() != got {
				t.Fatal("page boundaries changed embedded guide")
			}
			t.Logf("%d pages reconstructed %d runes", count, len([]rune(got)))
		})
	}
}
