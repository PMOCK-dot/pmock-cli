package clientbridge

import (
	"context"
	"strings"
	"testing"
)

func TestModuleReplayNeverFallsBackToWholeFlow(t *testing.T) {
	for _, id := range []any{nil, "", "  ", false, 42} {
		err := checkEditorSupport(context.Background(), "flow_run", map[string]any{"moduleId": id}, 0, "")
		if err == nil || !strings.Contains(err.Error(), "INVALID_ARGS") {
			t.Fatalf("invalid module %v: %v", id, err)
		}
	}
	if err := checkEditorSupport(context.Background(), "flow_run", map[string]any{"moduleId": "nested"}, 0, ""); err == nil {
		t.Fatal("module replay allowed without a capability response")
	}
	if err := checkEditorSupport(context.Background(), "flow_run", map[string]any{}, 0, ""); err != nil {
		t.Fatalf("ordinary replay changed: %v", err)
	}
}
