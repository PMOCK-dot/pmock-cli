package clientbridge

import (
	"context"
	"strings"
	"testing"
)

// A malformed preview must fail before even looking up the desktop schema.
func TestInvalidPreviewArgumentsNeverReachDesktop(t *testing.T) {
	for _, tool := range []string{"flow_edit", "flow_compose"} {
		for _, params := range []map[string]any{
			{"dryRun": "true"}, {"dryRun": 1}, {"dryRun": nil}, {"previewId": nil}, {"previewId": false}, {"previewId": ""}, {"previewId": "  "}, {"dryRun": true, "previewId": "ticket"},
		} {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			err := checkEditorSupport(ctx, tool, params, 0, "")
			if err == nil || !strings.HasPrefix(err.Error(), "INVALID_ARGS:") {
				t.Errorf("%s %v: %v", tool, params, err)
			}
		}
	}
}
