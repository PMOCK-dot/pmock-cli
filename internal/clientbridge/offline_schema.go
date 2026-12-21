package clientbridge

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

// Generated from desktop TOOLS by scripts/rpa-export-schema.cjs --write.
//
//go:embed editor_schema.json
var editorSchemas []byte

// For explicit documentation requests only. Runtime support checks use sendEditor directly.
func offlineSchema(name string) (EditorResult, error) {
	var tools map[string]map[string]json.RawMessage
	if err := json.Unmarshal(editorSchemas, &tools); err != nil {
		return EditorResult{}, err
	}
	tool := tools[name]
	if tool == nil {
		return EditorResult{}, fmt.Errorf("unknown editor tool %q", name)
	}
	tool["schemaSource"] = json.RawMessage(`"cli_snapshot"`)
	tool["runtimeVerified"] = json.RawMessage("false")
	text, err := json.Marshal(tool)
	if err != nil {
		return EditorResult{}, err
	}
	return EditorResult{Content: []EditorContent{{Type: "text", Text: string(text)}}}, nil
}

// Use the snapshot only as a fast path for known spellings, never as proof
// that a particular desktop supports a requested guard.
type editorFields struct {
	Input struct {
		Properties map[string]json.RawMessage `json:"properties"`
	} `json:"inputSchema"`
}

var editorFieldIndex = func() map[string]editorFields {
	var tools map[string]editorFields
	if json.Unmarshal(editorSchemas, &tools) != nil {
		return nil
	}
	return tools
}()

func unfamiliarEditorFields(name string, params map[string]any) bool {
	switch name {
	case "flow_edit", "flow_compose", "flow_run", "flow_save", "screen_act":
		fields := editorFieldIndex[name].Input.Properties
		for key := range params {
			if _, ok := fields[key]; !ok {
				return true
			}
		}
	}
	return false
}
