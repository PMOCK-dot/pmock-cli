package clientbridge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// ErrEditorUnconfirmed marks a missing result from the operation itself, never a schema preflight.
var ErrEditorUnconfirmed = errors.New("REVIEW_REQUIRED: editor reply unconfirmed; inspect the original session and device before retrying")

// EditorResult keeps image payloads separate from text through the CLI and MCP transports.
type EditorResult struct {
	StructuredContent *EditorFailureMetadata `json:"structuredContent,omitempty"`
	Content           []EditorContent        `json:"content"`
	IsError           bool                   `json:"isError,omitempty"`
}

// Only forward the diagnostic fields, never arbitrary editor state.
type EditorFailureMetadata struct {
	Failure struct {
		Code     string `json:"code"`
		Category string `json:"category"`
	} `json:"failure"`
	Action *EditorActionReceipt `json:"action,omitempty"`
}

// Keep the phone outcome separate from any subsequent read or recording failure.
type EditorActionReceipt struct {
	Dispatched      bool   `json:"dispatched"`
	CompletedSteps  int    `json:"completedSteps"`
	ActionSucceeded bool   `json:"actionSucceeded"`
	Observed        bool   `json:"observed"`
	Recorded        bool   `json:"recorded"`
	ExpectationMet  *bool  `json:"expectationMet"`
	Outcome         string `json:"outcome"`
}

// Drop incomplete or incompatible optional evidence without losing the original error.
func (m *EditorFailureMetadata) UnmarshalJSON(data []byte) error {
	// Optional metadata must not invalidate the original editor verdict or leak a stale receipt.
	*m = EditorFailureMetadata{}
	envelope := receiptFields(data, "failure", "action")
	failure := receiptFields(envelope["failure"], "code", "category")
	var code, category string
	if json.Unmarshal(failure["code"], &code) != nil || json.Unmarshal(failure["category"], &category) != nil || !failureIdentifier(code, 'A', 'Z') || !failureIdentifier(category, 'a', 'z') {
		return nil
	}
	m.Failure.Code, m.Failure.Category = code, category
	action := envelope["action"]
	if len(action) == 0 {
		return nil
	}
	required := []string{"dispatched", "completedSteps", "actionSucceeded", "observed", "recorded", "outcome"}
	fields := receiptFields(action, append(required, "expectationMet")...)
	if v, present := fields["expectationMet"]; present && v == nil {
		return nil
	}
	for _, k := range required {
		if len(fields[k]) == 0 || string(fields[k]) == "null" {
			return nil
		}
	}
	var a EditorActionReceipt
	if json.Unmarshal(action, &a) != nil || a.CompletedSteps < 0 {
		return nil
	}
	switch a.Outcome {
	case "not_dispatched", "unknown", "succeeded", "failed":
	default:
		return nil
	}
	if a.Dispatched != (a.Outcome != "not_dispatched") || a.ActionSucceeded != (a.Outcome == "succeeded") || (!a.Dispatched && a.CompletedSteps != 0) || (a.Recorded && !a.ActionSucceeded) {
		return nil
	}
	// A timeout can yield false without a sample. A positive match requires a fresh screen.
	if (!a.Dispatched && a.Observed) || (a.ExpectationMet != nil && (!a.ActionSucceeded || (*a.ExpectationMet && !a.Observed))) {
		return nil
	}
	m.Action = &a
	return nil
}

// encoding/json otherwise merges duplicate keys and accepts case-insensitive aliases.
// Never let a later field turn an uncertain device action into a preflight rejection.
// Decode only named fields. A second spelling invalidates that field, not its siblings.
func receiptFields(raw []byte, names ...string) map[string]json.RawMessage {
	d := json.NewDecoder(bytes.NewReader(raw))
	if tok, err := d.Token(); err != nil || tok != json.Delim('{') {
		return nil
	}
	fields := make(map[string]json.RawMessage)
	for d.More() {
		token, err := d.Token()
		key, ok := token.(string)
		if err != nil || !ok {
			return nil
		}
		var value json.RawMessage
		if d.Decode(&value) != nil {
			return nil
		}
		for _, name := range names {
			if !strings.EqualFold(name, key) {
				continue
			}
			if _, exists := fields[name]; exists || key != name {
				fields[name] = nil
			} else {
				fields[name] = value
			}
			break
		}
	}
	if _, err := d.Token(); err != nil {
		return nil
	}
	return fields
}

// Accept future symbolic codes without treating free-form diagnostic text as metadata.
func failureIdentifier(s string, low, high byte) bool {
	if len(s) == 0 || len(s) > 64 || s[0] < low || s[0] > high {
		return false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if (c < low || c > high) && c != '_' && (c < '0' || c > '9') {
			return false
		}
	}
	return true
}

type EditorContent struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitempty"`
	Data     []byte `json:"data,omitempty"`
	MIMEType string `json:"mimeType,omitempty"`
}

// The editor waits up to 120s for the renderer. Never replay a possible mutation.
var editorClient = &http.Client{Timeout: 125 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func CallEditor(ctx context.Context, name string, params map[string]any, describe bool) (EditorResult, error) {
	var result EditorResult
	if !Enabled() {
		if describe {
			return offlineSchema(name)
		}
		return result, fmt.Errorf("PMOCK client link disabled by %s", EnvLink)
	}
	// An editor may open or switch while the MCP process stays alive. Discover
	// once per request and pin both preflight and dispatch to that runtime.
	info, err := discoverRuntime()
	if err != nil {
		if describe {
			return offlineSchema(name)
		}
		return result, errors.New("open the PMOCK desktop client and enable AI collaboration in the RPA editor")
	}
	if params == nil {
		params = map[string]any{}
	}
	if !describe {
		if err := checkEditorSupport(ctx, name, params, info.Port, info.Token); err != nil {
			return result, err
		}
	}
	result, err = sendEditor(ctx, name, params, describe, info.Port, info.Token)
	if err != nil && !describe {
		// Preserve the cause for local callers. A missing reply cannot establish dispatch status.
		err = fmt.Errorf("%w: %w", ErrEditorUnconfirmed, err)
	}
	if err == nil || describe || name != "flow_edit" || params["dryRun"] != false || ctx.Err() != nil {
		return result, err
	}
	base, _ := params["repairBase"].(string)
	preview, _ := params["previewId"].(string)
	session, _ := params["sessionId"].(string)
	if base == "" || preview == "" || session == "" || len(params) != 4 {
		return result, err
	}
	// A missing response is not permission to send another edit. Only a
	// ticket-only commit can be identified without comparing the original ops.
	probe, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	query := map[string]any{"sessionId": session, "repairBase": base}
	if checkEditorSupport(probe, "session_info", query, info.Port, info.Token) == nil {
		receipt, readErr := sendEditor(probe, "session_info", query, false, info.Port, info.Token)
		if readErr == nil && !receipt.IsError && len(receipt.Content) == 1 && receipt.Content[0].Type == "text" &&
			confirmedRepairReceipt(receipt.Content[0].Text, preview) {
			return receipt, nil
		}
	}
	return EditorResult{}, fmt.Errorf("REVIEW_REQUIRED: repair commit unconfirmed; inspect original session before continuing: %w", err)
}

// Recovery is proof of a prior write. Reject duplicate or mis-cased evidence
// instead of allowing encoding/json to overwrite a contradictory earlier value.
func confirmedRepairReceipt(text, preview string) bool {
	data := []byte(text)
	if !json.Valid(data) {
		return false
	}
	fields := receiptFields(data, "repairState", "previewId", "dispatched")
	var state, id string
	return json.Unmarshal(fields["repairState"], &state) == nil && state == "applied" &&
		json.Unmarshal(fields["previewId"], &id) == nil && id == preview &&
		string(fields["dispatched"]) == "false"
}

// Pin discovery and dispatch to one desktop runtime. An older client may ignore
// unknown arguments and execute a replay without its requested safeguards.
func checkEditorSupport(ctx context.Context, name string, params map[string]any, port int, token string) error {
	// A misspelled safeguard must not silently turn a preview into an edit.
	// Only unfamiliar keys require extra discovery; newer desktops may add fields.
	unknown := unfamiliarEditorFields(name, params)
	_, after := params["after"]
	branchValue, branch := params["branch"]
	if name == "flow_compose" && branch && !validComposeBranch(branchValue) {
		return errors.New("INVALID_ARGS: branch must name an exit or be a positive IF case number starting at 1")
	}
	_, inline := params["inlineMain"]
	destination := name == "flow_compose" && (after || branch || inline)
	_, repair := params["repairBase"]
	status := name == "session_info" && repair
	repair = name == "flow_edit" && repair
	_, listProbe := params["listProbe"]
	listProbe = name == "screen_observe" && listProbe
	_, dryRun := params["dryRun"]
	_, previewID := params["previewId"]
	preview := (name == "flow_edit" || name == "flow_compose") && (dryRun || previewID)
	// Never let a mistyped preview flag or empty ticket degrade to a direct write.
	if preview {
		dry, valid := params["dryRun"].(bool)
		if dryRun && !valid {
			return errors.New("INVALID_ARGS: dryRun must be a boolean")
		}
		if previewID {
			id, ok := params["previewId"].(string)
			if !ok || strings.TrimSpace(id) == "" {
				return errors.New("INVALID_ARGS: previewId must be a non-empty string")
			}
			if dry {
				return errors.New("INVALID_ARGS: dryRun=true cannot be combined with previewId")
			}
		}
	}
	_, unique := params["requireUnique"]
	_, progress := params["guardProgress"]
	_, screenExpect := params["expect"]
	guarded := name == "screen_act" && (unique || progress || screenExpect)
	_, receipt := params["actionId"]
	receipt = receipt && (name == "screen_act" || name == "session_info")
	_, scoped := params["authoringId"]
	if !destination && !unknown && !guarded && !receipt && !preview && !scoped && !listProbe && !repair && name != "flow_run" && name != "session_info" {
		return nil
	}
	_, tracked := params["verificationId"]
	if scoped && name == "flow_run" && !tracked {
		return errors.New("INVALID_ARGS: authoringId requires verificationId for tracked replay")
	}
	_, hasAuto := params["autoRepair"]
	_, hasSafe := params["replaySafe"]
	moduleID, hasModule := params["moduleId"]
	moduleReplay := name == "flow_run" && hasModule
	if moduleReplay {
		id, ok := moduleID.(string)
		if !ok || strings.TrimSpace(id) == "" {
			return errors.New("INVALID_ARGS: moduleId must identify a module")
		}
	}
	route, hasRoute := params["returnViaBack"]
	withRoute := name == "flow_run" && hasRoute
	bounded := name == "flow_run" && (hasAuto || hasSafe || withRoute)
	if withRoute {
		invalid := errors.New("INVALID_ARGS: returnViaBack requires a dedicated full replay, outputs and 1-4 visible page markers")
		var path []map[string]map[string]any
		var rules []json.RawMessage
		data, routeErr := json.Marshal(route)
		outputData, outputErr := json.Marshal(params["outputs"])
		if moduleReplay || routeErr != nil || outputErr != nil || json.Unmarshal(data, &path) != nil || len(path) < 1 || len(path) > 4 || json.Unmarshal(outputData, &rules) != nil || len(rules) == 0 {
			return invalid
		}
		for _, page := range path {
			if len(page) != 1 || len(page["visible"]) == 0 {
				return invalid
			}
		}
	}
	if bounded && (params["autoRepair"] != true || params["replaySafe"] != true || params["expect"] == nil || tracked) {
		return errors.New("INVALID_ARGS: automatic repair requires autoRepair=true, replaySafe=true and expect without verificationId")
	}
	_, asserted := params["expect"]
	// A legacy runtime may treat null or a scalar as an absent assertion.
	// Keep intentional plain runs distinct from malformed business checks.
	if name == "flow_run" && asserted {
		payload, err := json.Marshal(params["expect"])
		if err != nil || len(payload) == 0 || payload[0] != '{' {
			return errors.New("INVALID_ARGS: expect must be an object")
		}
	}
	rawOutputs, outputs := params["outputs"]
	// Check the JSON wire shape for both typed callers and decoded MCP input.
	ordered, orderedRows, sequence := false, false, false
	if outputs {
		payload, err := json.Marshal(rawOutputs)
		var rules []map[string]json.RawMessage
		if err != nil || json.Unmarshal(payload, &rules) != nil || rules == nil {
			return errors.New("INVALID_ARGS: outputs must be an array of checks")
		}
		if name == "flow_run" && (len(rules) < 1 || len(rules) > 32) {
			return errors.New("INVALID_ARGS: outputs must contain 1 to 32 checks")
		}
		for _, rule := range rules {
			if rule == nil {
				return errors.New("INVALID_ARGS: each output check must be an object")
			}
			if _, ok := rule["writeSequence"]; ok {
				sequence = true
			}
			if _, ok := rule["orderedRows"]; ok {
				orderedRows = true
			}
			if _, ok := rule["orderedKeys"]; ok {
				ordered = true
			}
		}
	}
	if !destination && !unknown && !moduleReplay && (!guarded && !receipt && !preview && !scoped && !listProbe && !repair && !status && !tracked && !asserted && !outputs) {
		return nil
	}
	tools := []string{name}
	if (tracked && name == "flow_run") || (receipt && name == "screen_act") {
		tools = append(tools, "session_info")
	}
	probe, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	for _, tool := range tools {
		result, err := sendEditor(probe, tool, nil, true, port, token)
		if err != nil {
			return fmt.Errorf("EDITOR_CAPABILITY_UNKNOWN: request not dispatched: %w", err)
		}
		// Only decode fields the request relies on. Other properties may use JSON Schema unions.
		var schema struct {
			Name  string `json:"name"`
			Input struct {
				Required []string `json:"required"`
				AnyOf    []struct {
					Required []string `json:"required"`
				} `json:"anyOf"`
				Properties map[string]json.RawMessage `json:"properties"`
			} `json:"inputSchema"`
		}
		if result.IsError || len(result.Content) != 1 || result.Content[0].Type != "text" || json.Unmarshal([]byte(result.Content[0].Text), &schema) != nil || schema.Name != tool {
			return fmt.Errorf("EDITOR_CAPABILITY_MISMATCH: cannot verify %s schema; request not dispatched; check desktop version", tool)
		}
		if withRoute && tool == "flow_run" && schema.Input.Properties["returnViaBack"] == nil {
			return errors.New("EDITOR_CAPABILITY_MISMATCH: desktop does not advertise returnViaBack; no flow was started")
		}
		if unknown && tool == name {
			for key := range params {
				if _, ok := schema.Input.Properties[key]; !ok {
					return fmt.Errorf("INVALID_ARGS: unrecognized %s parameter; check exact names with describe=true; request not dispatched", tool)
				}
			}
		}
		type property struct {
			Type          string `json:"type"`
			OrderedRows   bool   `json:"x-pmock-orderedRows"`
			OrderedKeys   bool   `json:"x-pmock-orderedKeys"`
			WriteSequence bool   `json:"x-pmock-writeSequence"`
		}
		prop := func(key string) property {
			var p property
			if json.Unmarshal(schema.Input.Properties[key], &p) != nil {
				return property{}
			}
			return p
		}
		// Reuse the preview probe: a permissive old editor could append to main.
		if destination && ((after && prop("after").Type != "string") || (branch && !supportsBranch(schema.Input.Properties["branch"], params["branch"])) || (inline && prop("inlineMain").Type != "boolean")) {
			return errors.New("EDITOR_CAPABILITY_MISMATCH: flow_compose cannot verify the requested insertion point; request not dispatched; check desktop version")
		}
		if receipt && prop("actionId").Type != "string" {
			return fmt.Errorf("EDITOR_CAPABILITY_MISMATCH: %s does not advertise actionId; request not dispatched; check the original action before retrying", tool)
		}
		if guarded && tool == "screen_act" && ((unique && prop("requireUnique").Type != "boolean") || (progress && prop("guardProgress").Type != "boolean") || (screenExpect && prop("expect").Type != "object")) {
			return errors.New("EDITOR_CAPABILITY_MISMATCH: screen_act does not advertise requested action guards; request not dispatched; update desktop before continuing")
		}
		// The second probe for a phone action checks only receipt lookup, not screen action arguments.
		if name == "screen_act" && tool == "session_info" {
			continue
		}
		if scoped && prop("authoringId").Type != "string" {
			return fmt.Errorf("EDITOR_CAPABILITY_MISMATCH: %s does not advertise authoringId; request not dispatched", tool)
		}
		if withRoute && tool == "flow_run" && prop("returnViaBack").Type != "array" {
			return errors.New("EDITOR_CAPABILITY_MISMATCH: desktop does not advertise returnViaBack; no flow was started")
		}
		if moduleReplay && tool == "flow_run" && prop("moduleId").Type != "string" {
			return errors.New("EDITOR_CAPABILITY_MISMATCH: desktop does not support isolated module replay; no flow was started")
		}
		if preview && ((dryRun && prop("dryRun").Type != "boolean") || (previewID && prop("previewId").Type != "string")) {
			return fmt.Errorf("EDITOR_CAPABILITY_MISMATCH: %s does not advertise requested preview fields; request not dispatched; update desktop and preview again", tool)
		}
		if (listProbe && prop("listProbe").Type != "object") || (status && prop("repairBase").Type != "string") || (bounded && (prop("autoRepair").Type != "boolean" || prop("replaySafe").Type != "boolean")) || (tracked && prop("verificationId").Type != "string") || (outputs && prop("outputs").Type != "array") || (ordered && !prop("outputs").OrderedKeys) || (orderedRows && !prop("outputs").OrderedRows) || (sequence && !prop("outputs").WriteSequence) || (asserted && prop("expect").Type != "object") {
			return fmt.Errorf("EDITOR_CAPABILITY_MISMATCH: %s does not advertise requested editor fields; request not dispatched; update desktop and check original status before retrying", tool)
		}
		if repair {

			_, full := params["ops"]
			compact := false
			for _, branch := range schema.Input.AnyOf {
				if len(branch.Required) == 1 && branch.Required[0] == "repairBase" {
					compact = true
				}
			}
			for _, required := range schema.Input.Required {
				if required == "ops" {
					compact = false
				}
			}
			if prop("repairBase").Type != "string" || prop("dryRun").Type != "boolean" || prop("previewId").Type != "string" || (!full && !compact) {
				return fmt.Errorf("EDITOR_CAPABILITY_MISMATCH: flow_edit does not advertise requested repair mode; request not dispatched; check the desktop version and original diagnosis")
			}
		}
	}
	return nil
}

func sendEditor(ctx context.Context, name string, params map[string]any, describe bool, port int, token string) (EditorResult, error) {
	var result EditorResult
	payload := map[string]any{"name": name, "arguments": params}
	if describe {
		payload = map[string]any{"name": "describe", "tool": name}
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return result, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("http://127.0.0.1:%d/rpa/editor/call", port), bytes.NewReader(data))
	if err != nil {
		return result, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	res, err := editorClient.Do(req)
	if err != nil {
		invalidateCache()
		return result, fmt.Errorf("PMOCK editor unavailable; check the desktop client and operation status: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		if res.StatusCode == 401 {
			invalidateCache()
		}
		if res.StatusCode == 404 || res.StatusCode == 405 {
			return result, errors.New("update the PMOCK desktop client to use RPA editor tools")
		}
		return result, fmt.Errorf("PMOCK editor returned HTTP %d", res.StatusCode)
	}
	// A valid JSON prefix is not a confirmed result. Require the entire HTTP
	// body, including its framing, to end within the limit. Keep one extra
	// byte so a clipped stream cannot masquerade as EOF.
	body := &io.LimitedReader{R: res.Body, N: (32 << 20) + 1}
	decoder := json.NewDecoder(body)
	if err := decoder.Decode(&result); err != nil || len(result.Content) == 0 {
		return EditorResult{}, errors.New("invalid PMOCK editor response")
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF || body.N == 0 {
		return EditorResult{}, errors.New("invalid PMOCK editor response")
	}
	for _, part := range result.Content {
		if part.Type != "text" && (part.Type != "image" || len(part.Data) == 0 || part.MIMEType == "") {
			return EditorResult{}, errors.New("unsupported PMOCK editor content")
		}
	}
	return result, nil
}

// Branch names and numeric branch indexes are distinct wire types. An editor
// may support only one, or declare both in a JSON Schema type array.
func supportsBranch(raw json.RawMessage, value any) bool {
	var field struct {
		Type json.RawMessage `json:"type"`
	}
	if json.Unmarshal(raw, &field) != nil {
		return false
	}
	var want string
	switch value.(type) {
	case string:
		want = "string"
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64, json.Number:
		want = "number"
	default:
		return false
	}
	var single string
	if json.Unmarshal(field.Type, &single) == nil {
		return single == want
	}
	var types []string
	if json.Unmarshal(field.Type, &types) != nil {
		return false
	}
	for _, kind := range types {
		if kind == want {
			return true
		}
	}
	return false
}

// IF cases use one-based positions. Named exits are interpreted by the editor.
func validComposeBranch(value any) bool {
	if text, ok := value.(string); ok {
		text = strings.TrimSpace(text)
		return strings.Trim(text, "0") != ""
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return false
	}
	var index float64
	return json.Unmarshal(raw, &index) == nil && index >= 1 && index <= 9007199254740991 && index == float64(int64(index))
}
