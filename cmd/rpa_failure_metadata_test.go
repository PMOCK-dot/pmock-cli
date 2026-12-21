package cmd

import (
	"encoding/json"
	"github.com/PMOCK-dot/pmock-cli/internal/clientbridge"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"testing"
)

func TestEditorFailureEnvelope(t *testing.T) {
	for _, tc := range []struct{ name, wire, want string }{
		{"review", `{"isError":true,"structuredContent":{"failure":{"code":"REVIEW_REQUIRED","category":"review","raw":"private"},"debug":"private"}}`, `{"failure":{"code":"REVIEW_REQUIRED","category":"review"}}`},
		{"partial input", `{"isError":true,"structuredContent":{"failure":{"code":"FOCUS_UNVERIFIED","category":"review"},"action":{"dispatched":true,"completedSteps":1,"actionSucceeded":false,"observed":false,"recorded":false,"expectationMet":null,"outcome":"unknown","selector":"private","text":"private"}}}`, `{"failure":{"code":"FOCUS_UNVERIFIED","category":"review"},"action":{"dispatched":true,"completedSteps":1,"actionSucceeded":false,"observed":false,"recorded":false,"expectationMet":null,"outcome":"unknown"}}`},
		{"invalid outcome", `{"isError":true,"structuredContent":{"failure":{"code":"FOCUS_UNVERIFIED","category":"review"},"action":{"dispatched":true,"completedSteps":1,"actionSucceeded":false,"observed":false,"recorded":false,"expectationMet":null,"outcome":"private"}}}`, `{"failure":{"code":"FOCUS_UNVERIFIED","category":"review"}}`},
		{"missing dispatch", `{"isError":true,"structuredContent":{"failure":{"code":"FOCUS_UNVERIFIED","category":"review"},"action":{"completedSteps":1,"actionSucceeded":false,"observed":false,"recorded":false,"expectationMet":null,"outcome":"unknown"}}}`, `{"failure":{"code":"FOCUS_UNVERIFIED","category":"review"}}`},
		{"inconsistent receipt", `{"isError":true,"structuredContent":{"failure":{"code":"FOCUS_UNVERIFIED","category":"review"},"action":{"dispatched":false,"completedSteps":1,"actionSucceeded":false,"observed":false,"recorded":false,"expectationMet":null,"outcome":"unknown"}}}`, `{"failure":{"code":"FOCUS_UNVERIFIED","category":"review"}}`},
		{"legacy", `{"isError":true}`, ""},
		{"success", `{"structuredContent":{"failure":{"code":"INVALID_ARGS","category":"request"}}}`, ""},
		{"incomplete", `{"isError":true,"structuredContent":{"failure":{"code":"INVALID_ARGS"}}}`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var result clientbridge.EditorResult
			if err := json.Unmarshal([]byte(tc.wire), &result); err != nil {
				t.Fatal(err)
			}
			out := editorResultEnvelope(result)
			raw, err := json.Marshal(out)
			if err != nil {
				t.Fatal(err)
			}
			var wire struct {
				IsError    bool            `json:"isError"`
				Structured json.RawMessage `json:"structuredContent"`
			}
			if err = json.Unmarshal(raw, &wire); err != nil {
				t.Fatal(err)
			}
			if wire.IsError != result.IsError || string(wire.Structured) != tc.want {
				t.Fatalf("unexpected response %s", raw)
			}
		})
	}
}

func TestContradictoryAction(t *testing.T) {
	for _, tc := range []struct {
		name, outcome                   string
		dispatched, succeeded, observed bool
		met                             any
		steps                           int
		keep                            bool
	}{
		{"preflight", "not_dispatched", false, false, false, nil, 0, true},
		{"phantom expectation", "not_dispatched", false, false, true, true, 0, false},
		{"missing observation", "succeeded", true, true, false, true, 1, false},
		{"timeout without sample", "succeeded", true, true, false, false, 1, true},
		{"failed with fresh screen", "failed", true, false, true, nil, 0, true},
		{"failed with claimed match", "failed", true, false, true, true, 0, false},
		{"partial without reply", "unknown", true, false, false, nil, 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := map[string]any{"dispatched": tc.dispatched, "actionSucceeded": tc.succeeded, "observed": tc.observed, "recorded": false, "expectationMet": tc.met, "completedSteps": tc.steps, "outcome": tc.outcome}
			raw, err := json.Marshal(map[string]any{"failure": map[string]string{"code": "REVIEW_REQUIRED", "category": "review"}, "action": a})
			if err != nil {
				t.Fatal(err)
			}
			var meta clientbridge.EditorFailureMetadata
			if err = json.Unmarshal(raw, &meta); err != nil {
				t.Fatal(err)
			}
			if meta.Failure.Code != "REVIEW_REQUIRED" || (meta.Action != nil) != tc.keep {
				t.Fatalf("unexpected metadata %+v", meta)
			}
		})
	}
}

func TestMalformedFailureDoesNotReplaceEditorVerdict(t *testing.T) {
	for _, bad := range []string{
		`{"failure":{"code":"INVALID_ARGS\nprivate","category":"request"}}`,
		`{"failure":{"code":"INVALID_ARGS","category":"request: private"}}`,
		`{"failure":{"code":123,"category":"request"}}`,
		`{"failure":{"code":"INVALID_ARGS","category":[]}}`,
		`[]`,
	} {
		var result clientbridge.EditorResult
		if err := json.Unmarshal([]byte(`{"isError":true,"content":[{"type":"text","text":"original"}],"structuredContent":`+bad+`}`), &result); err != nil {
			t.Fatal(err)
		}
		out := editorResultEnvelope(result)
		if !out.IsError || !hasOriginalText(out.Content) {
			t.Fatal("lost original verdict")
		}
		if out.StructuredContent != nil {
			t.Fatalf("invalid metadata forwarded: %v", out.StructuredContent)
		}
	}
}

// A contradictory alias must not override the canonical dispatch flag and suggest a safe retry.
func TestAmbiguousActionReceipt(t *testing.T) {
	const base = `{"dispatched":true,"completedSteps":0,"actionSucceeded":false,"observed":false,"recorded":false,"expectationMet":null,"outcome":"unknown",`
	for _, tail := range []string{
		`"dispatched":false,"outcome":"not_dispatched"}`,
		`"Dispatched":false,"Outcome":"not_dispatched"}`,
		`"completedSteps":1,"completedSteps":0}`,
		`"expectationMet":true,"expectationMet":null}`,
	} {
		var result clientbridge.EditorResult
		raw := `{"isError":true,"content":[{"type":"text","text":"original"}],"structuredContent":{"failure":{"code":"ACTION_UNKNOWN","category":"review"},"action":` + base + tail + `}}`
		if err := json.Unmarshal([]byte(raw), &result); err != nil {
			t.Fatal(err)
		}
		out := editorResultEnvelope(result)
		if !out.IsError || !hasOriginalText(out.Content) {
			t.Fatalf("original error lost: %s", tail)
		}
		rawMeta, err := json.Marshal(out.StructuredContent)
		if err != nil || string(rawMeta) != `{"failure":{"code":"ACTION_UNKNOWN","category":"review"}}` {
			t.Errorf("unexpected forwarded metadata %s for %s: %v", rawMeta, tail, err)
		}
	}
}

func TestOuterReceiptConflict(t *testing.T) {
	const action = `{"dispatched":false,"completedSteps":0,"actionSucceeded":false,"observed":false,"recorded":false,"expectationMet":null,"outcome":"not_dispatched"}`
	const failure = `"failure":{"code":"ACTION_UNKNOWN","category":"review"}`
	for _, tc := range []struct {
		name, fields string
		keepFailure  bool
	}{
		{"replacement", failure + `,"action":{"dispatched":true},"action":` + action, true},
		{"case alias", failure + `,"action":{"dispatched":true},"Action":` + action, true},
		{"escaped alias", failure + `,"a\u0063tion":{"dispatched":true},"action":` + action, true},
		{"duplicate failure", failure + `,` + failure + `,"action":` + action, false},
		{"merged failure", `"failure":{"code":"ACTION_UNKNOWN"},"Failure":{"category":"review"},"action":` + action, false},
		{"ambiguous code", `"failure":{"code":"ACTION_UNKNOWN","Code":"INVALID_ARGS","category":"review"},"action":` + action, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var result clientbridge.EditorResult
			raw := `{"isError":true,"content":[{"type":"text","text":"original"}],"structuredContent":{` + tc.fields + `}}`
			if err := json.Unmarshal([]byte(raw), &result); err != nil {
				t.Fatal(err)
			}
			out := editorResultEnvelope(result)
			if !out.IsError || !hasOriginalText(out.Content) {
				t.Fatal("lost original error")
			}
			got, err := json.Marshal(out.StructuredContent)
			if err != nil {
				t.Fatal(err)
			}
			want := "null"
			if tc.keepFailure {
				want = "{" + failure + "}"
			}
			if string(got) != want {
				t.Errorf("got %s, want %s", got, want)
			}
		})
	}
}

func TestEditorWireContent(t *testing.T) {
	const payload = `{"isError":true,"content":[{"type":"text","text":"RECORD_FAILED"},{"type":"image","data":"AQID","mimeType":"image/png"},{"type":"text","text":"inspect before retry"}],"structuredContent":{"failure":{"code":"RECORD_FAILED","category":"review"},"action":{"dispatched":true,"completedSteps":1,"actionSucceeded":true,"observed":true,"recorded":false,"expectationMet":null,"outcome":"succeeded","input":"private"}}}`
	var result clientbridge.EditorResult
	if err := json.Unmarshal([]byte(payload), &result); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(editorResultEnvelope(result))
	if err != nil {
		t.Fatal(err)
	}
	var wire struct {
		IsError    bool                                          `json:"isError"`
		Content    []struct{ Type, Text, Data, MIMEType string } `json:"content"`
		Structured struct {
			Action  map[string]any    `json:"action"`
			Failure map[string]string `json:"failure"`
		} `json:"structuredContent"`
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatal(err)
	}
	if !wire.IsError || len(wire.Content) != 3 {
		t.Fatalf("lost error or content: %s", raw)
	}
	if wire.Content[0].Text != "RECORD_FAILED" || wire.Content[1].Type != "image" || wire.Content[1].Data != "AQID" || wire.Content[1].MIMEType != "image/png" || wire.Content[2].Text != "inspect before retry" {
		t.Fatalf("content changed: %s", raw)
	}
	a := wire.Structured.Action
	if wire.Structured.Failure["code"] != "RECORD_FAILED" || a["dispatched"] != true || a["actionSucceeded"] != true || a["recorded"] != false || a["input"] != nil {
		t.Fatalf("lost device outcome or leaked input: %s", raw)
	}
}

func hasOriginalText(items []mcp.Content) bool {
	if len(items) != 1 {
		return false
	}
	text, ok := items[0].(*mcp.TextContent)
	return ok && text.Text == "original"
}

func TestEditorDiagnostic(t *testing.T) {
	for _, tc := range []struct{ name, raw, want string }{
		{"legacy", `{"isError":true,"content":[{"type":"text","text":"private page text"}]}`, "RPA editor error; inspect the JSON result before retrying"},
		{"no content", `{"isError":true}`, "RPA editor error; inspect the JSON result before retrying"},
		{"recording failed", `{"isError":true,"content":[{"type":"text","text":"private input"}],"structuredContent":{"failure":{"code":"RECORD_FAILED","category":"review"},"action":{"dispatched":true,"completedSteps":1,"actionSucceeded":true,"observed":true,"recorded":false,"expectationMet":null,"outcome":"succeeded"}}}`, "RECORD_FAILED (review); action=succeeded completedSteps=1 recorded=false; check device state before retrying"},
		{"interrupted", `{"isError":true,"structuredContent":{"failure":{"code":"ACTION_UNKNOWN","category":"review"},"action":{"dispatched":true,"completedSteps":1,"actionSucceeded":false,"observed":false,"recorded":false,"expectationMet":null,"outcome":"unknown"}}}`, "ACTION_UNKNOWN (review); action=unknown completedSteps=1 recorded=false; check device state before retrying"},
		{"invalid metadata", `{"isError":true,"structuredContent":{"failure":{"code":"INVALID_ARGS: private","category":"request"}}}`, "RPA editor error; inspect the JSON result before retrying"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var result clientbridge.EditorResult
			if err := json.Unmarshal([]byte(tc.raw), &result); err != nil {
				t.Fatal(err)
			}
			if got := editorDiagnostic(result); got != tc.want {
				t.Errorf("got %q want %q", got, tc.want)
			}
		})
	}
}

func TestEditorOutputParity(t *testing.T) {
	for _, tc := range []struct {
		name           string
		failed         bool
		metadata, want string
	}{
		{"success with stale failure", false, `{"failure":{"code":"ACTION_UNKNOWN","category":"review"}}`, ""},
		{"malformed failure", true, `{"failure":{"code":123,"category":"request"}}`, ""},
		{"ambiguous failure", true, `{"failure":{"code":"ACTION_UNKNOWN","category":"review"},"failure":{"code":"INVALID_ARGS","category":"request"}}`, ""},
		{"real failure", true, `{"failure":{"code":"RECORD_FAILED","category":"review"}}`, `{"failure":{"code":"RECORD_FAILED","category":"review"}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var result clientbridge.EditorResult
			if err := json.Unmarshal([]byte(`{"content":[{"type":"text","text":"original"}],"structuredContent":`+tc.metadata+`}`), &result); err != nil {
				t.Fatal(err)
			}
			result.IsError = tc.failed
			for _, output := range []any{editorOutput(result), editorResultEnvelope(result)} {
				raw, err := json.Marshal(output)
				if err != nil {
					t.Fatal(err)
				}
				var wire struct {
					IsError  bool                    `json:"isError"`
					Content  []struct{ Text string } `json:"content"`
					Metadata json.RawMessage         `json:"structuredContent"`
				}
				if err := json.Unmarshal(raw, &wire); err != nil {
					t.Fatal(err)
				}
				if wire.IsError != tc.failed || len(wire.Content) != 1 || wire.Content[0].Text != "original" || string(wire.Metadata) != tc.want {
					t.Fatalf("inconsistent editor result: %s", raw)
				}
			}
		})
	}
}
