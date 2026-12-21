package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/PMOCK-dot/pmock-cli/internal/clientbridge"
	"github.com/PMOCK-dot/pmock-cli/internal/exitcode"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
)

type localGroup struct {
	name, description string
	actions           []string
}

var editorGroups = []localGroup{
	{"editor", "Work on an open PMOCK RPA flow. Enable AI collaboration first. Start with sessions and info; compose with params.module + params.steps (dryRun to preview), edit with params.ops, validate before run, save requests user confirmation.", []string{"sessions", "info", "get", "compose", "edit", "validate", "run", "save"}},
	{"screen", "Observe the phone in an open PMOCK RPA editor or perform one action. Observe before acting; refresh refs after every action. Use params.image for screenshots.", []string{"observe", "act"}},
}

func (g localGroup) operation(action string) string {
	for _, a := range g.actions {
		if a == action {
			switch a {
			case "sessions":
				return "session_list"
			case "info":
				return "session_info"
			}
			if g.name == "screen" {
				return "screen_" + a
			}
			return "flow_" + a
		}
	}
	return ""
}

type editorArgs struct {
	Action   string         `json:"action" jsonschema:"Action from the tool description"`
	Params   map[string]any `json:"params,omitempty" jsonschema:"Operation arguments; include sessionId when several editors are open"`
	Describe bool           `json:"describe,omitempty" jsonschema:"Return the argument schema without executing the action"`
}

func registerEditorTools(srv *mcp.Server) {
	for _, group := range editorGroups {
		desc := group.description + " Actions: " + strings.Join(group.actions, ", ") + ". Set describe=true to inspect an action's params schema before calling it. Offline cli_snapshot schemas are documentation only; recheck after connecting."
		mcp.AddTool(srv, &mcp.Tool{Name: "pmock_rpa_" + group.name, Description: desc}, func(ctx context.Context, req *mcp.CallToolRequest, args editorArgs) (*mcp.CallToolResult, any, error) {
			op := group.operation(args.Action)
			if op == "" {
				return mcpError("Unknown action; choose " + strings.Join(group.actions, ", ")), nil, nil
			}
			if req != nil && req.Params != nil && len(req.Params.Arguments) > 0 {
				if err := checkEditorKeys(string(req.Params.Arguments)); err != nil {
					if errors.Is(err, errRoundedEditorInteger) {
						return mcpError(err.Error()), nil, nil
					}
					return mcpError("duplicate or invalid editor argument"), nil, nil
				}
			}
			if !safeEditorNumbers(args.Params) {
				return mcpError(editorNumberError), nil, nil
			}
			result, err := clientbridge.CallEditor(ctx, op, args.Params, args.Describe)
			if errors.Is(err, clientbridge.ErrEditorUnconfirmed) {
				out := mcpError(clientbridge.ErrEditorUnconfirmed.Error())
				meta := &clientbridge.EditorFailureMetadata{}
				meta.Failure.Code, meta.Failure.Category = "REVIEW_REQUIRED", "review"
				out.StructuredContent = meta
				return out, nil, nil
			}
			if err != nil {
				return mcpError(err.Error()), nil, nil
			}
			return editorResultEnvelope(result), nil, nil
		})
	}
}

// Both transports decode JSON numbers as float64. Reject unsafe magnitudes before
// forwarding a rounded business identifier to the JavaScript editor.
func safeEditorNumbers(value any) bool {
	switch v := value.(type) {
	case float64:
		return v >= -9007199254740991 && v <= 9007199254740991
	case map[string]any:
		for _, item := range v {
			if !safeEditorNumbers(item) {
				return false
			}
		}
	case []any:
		for _, item := range v {
			if !safeEditorNumbers(item) {
				return false
			}
		}
	}
	return true
}

const editorNumberError = "integer outside the safe JSON range; pass long identifiers as strings"

var errRoundedEditorInteger = errors.New("fraction rounded to an integer; use a string for exact values")

// Check decimal scale before float64 conversion can turn a fractional branch
// into a valid integer or a nonzero threshold into zero. Never expand exponents.
func roundedEditorInteger(n json.Number) bool {
	v, err := n.Float64()
	if err != nil || v < -9007199254740991 || v > 9007199254740991 || v != float64(int64(v)) {
		return false
	}
	digits, exponent, hasExponent := strings.Cut(strings.TrimPrefix(n.String(), "-"), "e")
	if !hasExponent {
		digits, exponent, hasExponent = strings.Cut(digits, "E")
	}
	whole, fraction, _ := strings.Cut(digits, ".")
	mantissa := strings.TrimRight(whole+fraction, "0")
	if mantissa == "" {
		return false
	}
	power := 0
	if hasExponent {
		power, err = strconv.Atoi(exponent)
		if err != nil {
			return true
		}
	}
	return power < len(mantissa)-len(whole)
}

// Inspect raw JSON before a decoder silently replaces an earlier preview flag,
// target or assertion. Keys are compared after JSON string unescaping, per object.
func checkEditorKeys(raw string) error {
	d := json.NewDecoder(strings.NewReader(raw))
	d.UseNumber()
	var visit func() error
	visit = func() error {
		token, err := d.Token()
		if err != nil {
			return err
		}
		if number, ok := token.(json.Number); ok && roundedEditorInteger(number) {
			return errRoundedEditorInteger
		}
		delim, ok := token.(json.Delim)
		if !ok {
			return nil
		}
		if delim != '{' && delim != '[' {
			return fmt.Errorf("unexpected delimiter")
		}
		var keys map[string]bool
		if delim == '{' {
			keys = make(map[string]bool)
		}
		for d.More() {
			if keys != nil {
				k, err := d.Token()
				if err != nil {
					return err
				}
				key, ok := k.(string)
				if !ok || keys[key] {
					return fmt.Errorf("duplicate editor argument")
				}
				keys[key] = true
			}
			if err := visit(); err != nil {
				return err
			}
		}
		_, err = d.Token()
		return err
	}
	return visit()
}

func addEditorCommands(root *cobra.Command) {
	for _, group := range editorGroups {
		parent := ensureGroup(root, []string{"rpa", group.name})
		parent.Short = group.description
		for _, action := range group.actions {
			var payloads, sessions []string
			var describe bool
			command := &cobra.Command{Use: action, Short: fmt.Sprintf("Local RPA %s: %s (use --describe for parameters)", group.name, action), Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
				// Cobra commands can be executed again, including after a usage error.
				defer func() { payloads, sessions, describe = nil, nil, false }()
				// Keep each occurrence intact: a second flag must not replace a preview or target.
				if len(payloads) > 1 {
					return exitcode.Usagef("--json may only be supplied once")
				}
				if len(sessions) > 1 {
					return exitcode.Usagef("--session-id may only be supplied once")
				}
				raw := "{}"
				if len(payloads) == 1 {
					raw = payloads[0]
				}
				var params map[string]any
				if err := json.Unmarshal([]byte(raw), &params); err != nil || params == nil {
					return exitcode.Usagef("--json requires a JSON object")
				}
				if err := checkEditorKeys(raw); err != nil {
					if errors.Is(err, errRoundedEditorInteger) {
						return exitcode.Usagef("%s", err)
					}
					return exitcode.Usagef("duplicate or invalid editor argument")
				}
				if !safeEditorNumbers(params) {
					return exitcode.Usagef("%s", editorNumberError)
				}
				if len(sessions) == 1 {
					session := sessions[0]
					if strings.TrimSpace(session) == "" {
						return exitcode.Usagef("empty --session-id")
					}
					// A preview or action must never be silently redirected to a different editor.
					if target, present := params["sessionId"]; present && target != session {
						return exitcode.Usagef("JSON sessionId must match --session-id")
					}
					params["sessionId"] = session
				}
				if dry, _ := cmd.Flags().GetBool("dry-run"); dry {
					return json.NewEncoder(cmd.OutOrStdout()).Encode(map[string]any{"name": group.operation(action), "arguments": params, "describe": describe})
				}
				result, err := clientbridge.CallEditor(cmd.Context(), group.operation(action), params, describe)
				if err != nil {
					return exitcode.Runtimef("%v", err)
				}
				if err := json.NewEncoder(cmd.OutOrStdout()).Encode(editorOutput(result)); err != nil {
					return exitcode.Runtimef("%v", err)
				}
				if result.IsError {
					return exitcode.Businessf("%s", editorDiagnostic(result))
				}
				return nil
			}}
			command.Flags().StringArrayVar(&payloads, "json", nil, "operation arguments as a JSON object")
			command.Flags().StringArrayVar(&sessions, "session-id", nil, "target editor session from rpa editor sessions")
			command.Flags().BoolVar(&describe, "describe", false, "show the action schema without executing")
			parent.AddCommand(command)
		}
	}
}

// Do not publish stale or empty failure metadata on either transport.
func editorOutput(result clientbridge.EditorResult) clientbridge.EditorResult {
	if meta := result.StructuredContent; !result.IsError || meta == nil || meta.Failure.Code == "" || meta.Failure.Category == "" {
		result.StructuredContent = nil
	}
	return result
}

func editorResultEnvelope(result clientbridge.EditorResult) *mcp.CallToolResult {
	out := &mcp.CallToolResult{IsError: result.IsError}
	if meta := editorOutput(result).StructuredContent; meta != nil {
		out.StructuredContent = meta
	}
	for _, item := range result.Content {
		if item.Type == "image" {
			out.Content = append(out.Content, &mcp.ImageContent{Data: item.Data, MIMEType: item.MIMEType})
		} else {
			out.Content = append(out.Content, &mcp.TextContent{Text: item.Text})
		}
	}
	return out
}

// Stdout already carries the complete editor result. Keep page text, screenshots and
// user input out of the internal error returned to callers. Business errors are quiet.
func editorDiagnostic(result clientbridge.EditorResult) string {
	meta := result.StructuredContent
	if meta == nil || meta.Failure.Code == "" || meta.Failure.Category == "" {
		return "RPA editor error; inspect the JSON result before retrying"
	}
	summary := meta.Failure.Code + " (" + meta.Failure.Category + ")"
	if a := meta.Action; a != nil {
		summary += fmt.Sprintf("; action=%s completedSteps=%d recorded=%t", a.Outcome, a.CompletedSteps, a.Recorded)
		if a.Dispatched {
			summary += "; check device state before retrying"
		}
	}
	return summary
}
