package clientbridge

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCombinedRecoveryRequiresAllEvidence(t *testing.T) {
	for _, missing := range []string{"actionId", "verificationId", "expect", "outputs", "orderedKeys", "orderedRows", "writeSequence", "authoringId", ""} {
		props := map[string]any{"actionId": map[string]string{"type": "string"}, "verificationId": map[string]string{"type": "string"}, "authoringId": map[string]string{"type": "string"}, "expect": map[string]string{"type": "object"}, "outputs": map[string]any{"type": "array", "x-pmock-orderedRows": missing != "orderedRows", "x-pmock-orderedKeys": missing != "orderedKeys", "x-pmock-writeSequence": missing != "writeSequence"}, "other": map[string]any{"type": []string{"string", "object"}}}
		delete(props, missing)
		schema, _ := json.Marshal(map[string]any{"name": "session_info", "inputSchema": map[string]any{"properties": props}})
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req map[string]any
			if json.NewDecoder(r.Body).Decode(&req) != nil || req["name"] != "describe" || req["tool"] != "session_info" || len(req) != 2 {
				t.Error("unexpected dispatch")
			}
			json.NewEncoder(w).Encode(map[string]any{"content": []map[string]string{{"type": "text", "text": string(schema)}}})
		}))
		params := map[string]any{"actionId": "a", "verificationId": "v", "authoringId": "t", "taskKind": "create", "expect": map[string]any{"visible": map[string]string{"text": "Done"}}, "outputs": []map[string]any{{"orderedRows": []map[string]any{{"title": "A", "price": 3}}}, {"orderedKeys": []string{"id"}}, {"writeSequence": []string{"one", "one"}}}}
		err := checkEditorSupport(context.Background(), "session_info", params, server.Listener.Addr().(*net.TCPAddr).Port, "test")
		server.Close()
		if missing == "" && err != nil || missing != "" && (err == nil || !strings.HasPrefix(err.Error(), "EDITOR_CAPABILITY_MISMATCH")) {
			t.Errorf("missing=%s err=%v", missing, err)
		}
	}
}
