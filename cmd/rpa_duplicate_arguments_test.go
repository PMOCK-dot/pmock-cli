package cmd

import (
	"bytes"
	"github.com/spf13/cobra"
	"strings"
	"testing"
)

func TestEditorConflictingArguments(t *testing.T) {
	for _, raw := range []string{`{"dryRun":true,"dryRun":false}`, `{"ops":[{"id":"private","\u0069d":"other"}]}`, `{"steps":[{"target":{"text":"private","text":"other"}}]}`} {
		root := &cobra.Command{Use: "fixture", SilenceUsage: true, SilenceErrors: true}
		root.PersistentFlags().Bool("dry-run", true, "")
		addEditorCommands(root)
		var out bytes.Buffer
		root.SetOut(&out)
		root.SetArgs([]string{"rpa", "editor", "compose", "--json", raw})
		err := root.Execute()
		if err == nil || !strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "private") || out.Len() != 0 {
			t.Fatalf("unexpected result %v %s", err, out.String())
		}
	}
	if err := checkEditorKeys(`{"steps":[{"text":"A"},{"text":"B"}],"params":{"Name":1,"name":2}}`); err != nil {
		t.Fatal(err)
	}
}

func TestEditorSessionConflict(t *testing.T) {
	for _, op := range [][]string{{"editor", "compose"}, {"editor", "edit"}, {"editor", "run"}, {"editor", "save"}, {"screen", "act"}} {
		for _, raw := range []string{`{"sessionId":"window-A"}`, `{"sessionId":null}`, `{"sessionId":[]}`, `{"sessionId":""}`} {
			root := &cobra.Command{Use: "fixture", SilenceUsage: true, SilenceErrors: true}
			root.PersistentFlags().Bool("dry-run", true, "")
			addEditorCommands(root)
			var out bytes.Buffer
			root.SetOut(&out)
			root.SetArgs([]string{"rpa", op[0], op[1], "--json", raw, "--session-id", "window-B"})
			err := root.Execute()
			if err == nil || !strings.Contains(err.Error(), "sessionId") || strings.Contains(err.Error(), "window-") || out.Len() != 0 {
				t.Fatalf("%v: conflicting destination accepted or exposed: %v %s", op, err, out.String())
			}
		}
	}
}

func TestRepeatedEditorFlags(t *testing.T) {
	for _, flags := range [][]string{{"--json", `{"dryRun":true}`, `--json={"dryRun":false}`}, {"--session-id", "window-A", "--session-id=window-B"}} {
		root := &cobra.Command{Use: "fixture", SilenceUsage: true, SilenceErrors: true}
		root.PersistentFlags().Bool("dry-run", true, "")
		addEditorCommands(root)
		var out bytes.Buffer
		root.SetOut(&out)
		root.SetArgs(append([]string{"rpa", "editor", "compose"}, flags...))
		err := root.Execute()
		if err == nil || !strings.Contains(err.Error(), flags[0]) || strings.Contains(err.Error(), "window-") || strings.Contains(err.Error(), "dryRun") || out.Len() != 0 {
			t.Fatalf("duplicate accepted or exposed: %v %s", err, out.String())
		}
	}
}

func TestEditorInvocationIsolation(t *testing.T) {
	root := &cobra.Command{Use: "fixture", SilenceUsage: true, SilenceErrors: true}
	root.PersistentFlags().Bool("dry-run", true, "")
	addEditorCommands(root)
	var out bytes.Buffer
	root.SetOut(&out)
	for i, flags := range [][]string{{"--session-id", "old-window", "--json", "{}", "--json={}"}, {"--json", "{}"}, {"--session-id=old-window", "--json", "{}"}, {}} {
		out.Reset()
		root.SetArgs(append([]string{"rpa", "editor", "compose"}, flags...))
		err := root.Execute()
		if (err != nil) != (i == 0) || strings.Contains(out.String(), "old-window") != (i == 2) {
			t.Fatalf("invocation %d: %v %s", i, err, out.String())
		}
	}
}
