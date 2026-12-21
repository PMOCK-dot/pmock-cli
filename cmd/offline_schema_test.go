package cmd

import (
	"context"
	"encoding/json"
	"github.com/PMOCK-dot/pmock-cli/internal/clientbridge"
	"path/filepath"
	"testing"
)

func TestOfflineDescriptionOnly(t *testing.T) {
	t.Setenv(clientbridge.EnvRuntime, filepath.Join(t.TempDir(), "missing.json"))
	for _, link := range []string{"0", "1"} {
		t.Setenv(clientbridge.EnvLink, link)
		for _, g := range editorGroups {
			for _, action := range g.actions {
				name := g.operation(action)
				result, err := clientbridge.CallEditor(context.Background(), name, nil, true)
				if err != nil || result.IsError || len(result.Content) != 1 {
					t.Fatalf("%s: %v", name, err)
				}
				var doc map[string]any
				if json.Unmarshal([]byte(result.Content[0].Text), &doc) != nil || doc["name"] != name || doc["schemaSource"] != "cli_snapshot" || doc["runtimeVerified"] != false || doc["inputSchema"] == nil {
					t.Fatal(name)
				}
				if _, err := clientbridge.CallEditor(context.Background(), name, nil, false); err == nil {
					t.Fatalf("unexpected offline success: %s", name)
				}
			}
		}
		if _, err := clientbridge.CallEditor(context.Background(), "flow_unknown", nil, true); err == nil {
			t.Fatal("accepted unknown tool")
		}
	}
}
