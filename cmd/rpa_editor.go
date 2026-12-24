package cmd

import (
	"context"
	"encoding/json"
	"fmt"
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
	{"editor", "For new flows or changed business rules, confirm a one-line flow with the user for simple tasks or a detailed flowchart for complex ones. Enable AI collaboration in the RPA editor. Start with sessions, info and get. Verify new or changed UI steps on the phone with pmock_rpa_screen before editing the open flow via params.ops. Check structure with validate before run. Save requests user confirmation.", []string{"sessions", "info", "get", "edit", "validate", "run", "save"}},
	{"screen", "Observe the phone before each authorized action and again afterwards to refresh refs and verify the result. Even with record=false, act operates the phone. Record only when authorized; do not add recorded steps twice. Use params.image for screenshots.", []string{"observe", "act"}},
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
		desc := group.description + " Actions: " + strings.Join(group.actions, ", ") + ". Set describe=true to inspect an action's params schema before calling it."
		mcp.AddTool(srv, &mcp.Tool{Name: "pmock_rpa_" + group.name, Description: desc}, func(ctx context.Context, _ *mcp.CallToolRequest, args editorArgs) (*mcp.CallToolResult, any, error) {
			op := group.operation(args.Action)
			if op == "" {
				return mcpError("Unknown action; choose " + strings.Join(group.actions, ", ")), nil, nil
			}
			result, err := clientbridge.CallEditor(ctx, op, args.Params, args.Describe)
			if err != nil {
				return mcpError(err.Error()), nil, nil
			}
			out := &mcp.CallToolResult{IsError: result.IsError}
			for _, item := range result.Content {
				if item.Type == "image" {
					out.Content = append(out.Content, &mcp.ImageContent{Data: item.Data, MIMEType: item.MIMEType})
				} else {
					out.Content = append(out.Content, &mcp.TextContent{Text: item.Text})
				}
			}
			return out, nil, nil
		})
	}
}

func addEditorCommands(root *cobra.Command) {
	for _, group := range editorGroups {
		parent := ensureGroup(root, []string{"rpa", group.name})
		parent.Short = group.description
		for _, action := range group.actions {
			var raw, session string
			var describe bool
			command := &cobra.Command{Use: action, Short: fmt.Sprintf("Local RPA %s: %s (use --describe for parameters)", group.name, action), Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
				var params map[string]any
				if err := json.Unmarshal([]byte(raw), &params); err != nil || params == nil {
					return exitcode.Usagef("--json requires a JSON object")
				}
				if cmd.Flags().Changed("session-id") {
					if strings.TrimSpace(session) == "" {
						return exitcode.Usagef("empty --session-id")
					}
					params["sessionId"] = session
				}
				result, err := clientbridge.CallEditor(cmd.Context(), group.operation(action), params, describe)
				if err != nil {
					return exitcode.Runtimef("%v", err)
				}
				if err := json.NewEncoder(cmd.OutOrStdout()).Encode(result); err != nil {
					return exitcode.Runtimef("%v", err)
				}
				if result.IsError {
					return exitcode.Businessf("%s", result.Content[0].Text)
				}
				return nil
			}}
			command.Flags().StringVar(&raw, "json", "{}", "operation arguments as a JSON object")
			command.Flags().StringVar(&session, "session-id", "", "target editor session from rpa editor sessions")
			command.Flags().BoolVar(&describe, "describe", false, "show the action schema without executing")
			parent.AddCommand(command)
		}
	}
}
