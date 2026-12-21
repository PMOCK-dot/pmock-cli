package cmd

import (
	"encoding/json"
	"github.com/PMOCK-dot/pmock-cli/internal/clientbridge"
	"testing"
)

// Do not decode nested row data as map[string]any: adjacent IDs above 2^53
// would become the same float64 before the next lookup or assertion.
func TestEditorCollectedRowsRoundTrip(t *testing.T) {
	rows := `{"rows":[{"id":"1900000000000000123","code":"00000123"},{"id":"1900000000000000124","code":"00000124"}],"cursor":1900000000000000123,"amount":"12.3400","label":"订单 <A&B>"}`
	for _, failed := range []bool{false, true} {
		encoded, _ := json.Marshal(map[string]any{"isError": failed, "content": []map[string]string{{"type": "text", "text": rows}, {"type": "text", "text": "next"}}})
		var result clientbridge.EditorResult
		if err := json.Unmarshal(encoded, &result); err != nil {
			t.Fatal(err)
		}
		for name, output := range map[string]any{"cli": editorOutput(result), "mcp": editorResultEnvelope(result)} {
			data, err := json.Marshal(output)
			if err != nil {
				t.Fatal(err)
			}
			var got struct {
				IsError bool
				Content []struct{ Type, Text string }
			}
			if err = json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if got.IsError != failed || len(got.Content) != 2 || got.Content[0].Type != "text" || got.Content[0].Text != rows || got.Content[1].Text != "next" {
				t.Errorf("%s changed row data, order or outcome (failed=%v): %s", name, failed, data)
			}
		}
	}
}
