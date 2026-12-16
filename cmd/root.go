// Package cmd wires the generated OpenAPI catalog into a Cobra command tree.
package cmd

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/PMOCK-dot/pmock-cli/internal/build"
	"github.com/PMOCK-dot/pmock-cli/internal/clientbridge"
	"github.com/PMOCK-dot/pmock-cli/internal/config"
	"github.com/PMOCK-dot/pmock-cli/internal/exitcode"
	"github.com/PMOCK-dot/pmock-cli/internal/spec"
)

// globals are the persistent flags shared by every command.
type globals struct {
	format             string
	compact            bool
	baseURL            string
	accessKey          string
	secretKey          string
	timeout            time.Duration
	dryRun             bool
	yes                bool
	allowBusinessError bool
	verbose            bool
	// linkClient mirrors successful commands into a running PMOCK desktop
	// client. The MCP server disables it per inner CLI run because its tool
	// handler already reports activity/applied around the call.
	linkClient bool
}

func (g *globals) config() (*config.Config, error) {
	cfg, err := config.LoadForDisplay()
	if err != nil {
		return nil, exitcode.Usagef("%v", err)
	}
	if g.baseURL != "" {
		cfg.BaseURL = strings.TrimRight(g.baseURL, "/")
	}
	if g.accessKey != "" {
		cfg.AccessKey = g.accessKey
	}
	if g.secretKey != "" {
		cfg.SecretKey = g.secretKey
	}
	if g.timeout > 0 {
		cfg.Timeout = g.timeout
	}
	if err := cfg.Validate(); err != nil {
		return nil, exitcode.Usagef("%v", err)
	}
	return cfg, nil
}

var groupShort = map[string]string{
	"phone":          "Cloud phone assets, lifecycle, files and screen operations",
	"phone action":   "UI automation actions (click, swipe, input, ...)",
	"phone file":     "Files inside a cloud phone",
	"phone group":    "Cloud phone groups",
	"phone transfer": "Transfer phone ownership in three steps",
	"app":            "Applications installed on cloud phones",
	"app team-app":   "Shared team app library",
	"network":        "Proxies and network detection",
	"network group":  "Proxy groups",
	"rpa":            "RPA templates and tasks",
	"rpa template":   "RPA flow templates",
	"rpa task":       "RPA scheduled tasks",
	"product":        "Products, SKUs and pricing",
	"brand":          "Phone brands",
	"team":           "Team members and authorization",
	"task":           "Background task records",
	"tag":            "Tags for organizing phones",
	"order":          "Consumption and recharge records",
	"payment":        "Wallet balance, recharge config and top-up",
	"user":           "Account wallet",
}

// Execute builds the command tree and returns the process exit code.
func Execute(assets fs.FS) int {
	doc, err := spec.LoadFS(assets, "openapi/pmock-openapi.yaml")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return exitcode.Runtime
	}
	overlay, err := spec.LoadOverlayFS(assets, "openapi/overlay.yaml")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return exitcode.Runtime
	}
	catalog, err := spec.BuildCatalog(doc, overlay)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return exitcode.Runtime
	}

	root := newRoot(catalog, subSkills(assets))
	root.SetOut(os.Stdout)
	root.SetErr(os.Stderr)

	err = root.Execute()
	if err == nil {
		return exitcode.OK
	}

	code := exitcode.CodeOf(err)
	var coded *exitcode.Error
	if !errors.As(err, &coded) {
		// Cobra's own errors (unknown command, bad flag) are caller mistakes.
		code = exitcode.Usage
	}
	if !exitcode.IsQuiet(err) {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	}
	return code
}

// subSkills returns the embedded skills tree, or nil when the assets carry
// none (unit tests build a tree without one and fall back to --help text).
func subSkills(assets fs.FS) fs.FS {
	if assets == nil {
		return nil
	}
	sub, err := fs.Sub(assets, "skills")
	if err != nil {
		return nil
	}
	if _, err := fs.Stat(sub, "pmock-shared"); err != nil {
		return nil
	}
	return sub
}

func newRoot(catalog *spec.Catalog, skills fs.FS) *cobra.Command {
	return newRootWithSkills(catalog, true, skills)
}

// newRootWith builds the command tree. includeMCP is false while the MCP
// server executes a tool, otherwise `pmock-cli mcp` would be registered inside
// every tool invocation.
func newRootWith(catalog *spec.Catalog, includeMCP bool) *cobra.Command {
	return newRootWithSkills(catalog, includeMCP, nil)
}

// newRootWithSkills is newRootWith plus the embedded skills tree. skills may be
// nil: the commands then fall back to --help text instead of reference pages.
func newRootWithSkills(catalog *spec.Catalog, includeMCP bool, skills fs.FS) *cobra.Command {
	g := &globals{linkClient: includeMCP}

	root := &cobra.Command{
		Use:   "pmock-cli",
		Short: "PMOCK open API command line client",
		Long: `pmock-cli talks to the PMOCK open API with a team access key.

Cloud commands are standalone. Local rpa editor and rpa screen require the PMOCK desktop client.
Credentials are read from ~/.pmock-cli/config.json or from PMOCK_ACCESS_KEY /
PMOCK_SECRET_KEY.

EXIT CODES
  0  success
  1  business failure (API envelope code is not 0 or 200)
  2  usage or configuration error (nothing sent)
  3  runtime failure (network, timeout, 5xx, bad credentials)

EXAMPLES
  pmock-cli config init
  pmock-cli auth status
  pmock-cli phone list --page-size 10
  pmock-cli phone start --id 123
  pmock-cli phone action click --code ABC123 --pos-type 2 --pos 100,200

Use "pmock-cli docs <command>" for the full flag table of any command.`,
		Version:       build.Version,
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			switch g.format {
			case "json", "pretty", "table":
				reportCLIActivityToClient(g, cmd)
				return nil
			default:
				return exitcode.Usagef("invalid --format %q (want json, pretty or table)", g.format)
			}
		},
		PersistentPostRunE: func(cmd *cobra.Command, args []string) error {
			// Direct CLI calls (Codex/Claude shell tools) should light up the
			// desktop client just like `pmock-cli mcp` tool calls do.
			reportCLICommandToClient(g, cmd)
			return nil
		},
	}
	root.SetVersionTemplate("pmock-cli version {{.Version}}\n")

	pf := root.PersistentFlags()
	pf.StringVar(&g.format, "format", "json", "output format: json | pretty | table")
	pf.BoolVar(&g.compact, "compact", false, "emit compact JSON instead of indented JSON")
	pf.StringVar(&g.baseURL, "base-url", "", "API base URL (default "+config.DefaultBaseURL+")")
	pf.StringVar(&g.accessKey, "access-key", "", "access key (overrides config and env; prefer env in CI)")
	pf.StringVar(&g.secretKey, "secret-key", "", "secret key (overrides config and env; prefer env in CI)")
	pf.DurationVar(&g.timeout, "timeout", 0, "request timeout (default 30s)")
	pf.BoolVar(&g.dryRun, "dry-run", false, "print the request without sending it")
	pf.BoolVar(&g.yes, "yes", false, "confirm destructive operations and silence costly warnings")
	pf.BoolVar(&g.allowBusinessError, "allow-business-error", false, "exit 0 even when the API returns a non-zero code")
	pf.BoolVar(&g.verbose, "verbose", false, "log request lines and trace ids to stderr")

	root.AddCommand(newConfigCmd(g))
	root.AddCommand(newAuthCmd(g))
	root.AddCommand(newDoctorCmd(g, catalog))
	root.AddCommand(newDocsCmd(catalog, skills))
	root.AddCommand(newCommandsCmd(catalog))
	root.AddCommand(newVersionCmd())
	root.AddCommand(newSkillsCmd(catalog))

	addCatalog(root, catalog, g)
	addExtraCommands(root, g)
	if includeMCP {
		root.AddCommand(newMCPCmd(catalog, skills))
	}
	return root
}

// addExtraCommands registers hand-written commands that need more than one
// API call. They live next to the generated tree and share the same flags,
// output and exit contract.
func addExtraCommands(root *cobra.Command, g *globals) {
	phoneFile := ensureGroup(root, []string{"phone", "file"})
	phoneFile.AddCommand(newPhoneFileUploadCmd(g))
	root.AddCommand(newWatchCmd(g))
	addEditorCommands(root)
}

func addCatalog(root *cobra.Command, catalog *spec.Catalog, g *globals) {
	// Sort by path depth then name so groups are created before their leaves
	// and help output is stable.
	cmds := append([]*spec.Command{}, catalog.Commands...)
	sort.Slice(cmds, func(i, j int) bool {
		if len(cmds[i].PathParts) != len(cmds[j].PathParts) {
			return len(cmds[i].PathParts) < len(cmds[j].PathParts)
		}
		return cmds[i].FullPath() < cmds[j].FullPath()
	})

	for _, sc := range cmds {
		parent := ensureGroup(root, sc.PathParts[:len(sc.PathParts)-1])
		parent.AddCommand(newOperationCmd(sc, g))
	}
}

func ensureGroup(root *cobra.Command, parts []string) *cobra.Command {
	cur := root
	for i, part := range parts {
		var next *cobra.Command
		for _, c := range cur.Commands() {
			if c.Name() == part {
				next = c
				break
			}
		}
		if next == nil {
			key := strings.Join(parts[:i+1], " ")
			short := groupShort[key]
			if short == "" {
				short = part + " commands"
			}
			next = &cobra.Command{
				Use:   part,
				Short: short,
				RunE: func(cmd *cobra.Command, args []string) error {
					return cmd.Help()
				},
			}
			cur.AddCommand(next)
		}
		cur = next
	}
	return cur
}

// reportCLICommandToClient mirrors a successful CLI command into a running
// PMOCK desktop client. It is deliberately best-effort: the client is optional,
// and a missing or slow client must never change the CLI's exit code.
func reportCLIActivityToClient(g *globals, cmd *cobra.Command) {
	if !g.linkClient || g.dryRun || testing.Testing() {
		return
	}
	// Power-state changes are deferred to the post-run hook so the client does
	// not open a remote window onto a phone that is still off.
	deferred := clientbridge.DeferredActivity(cliCommandPath(cmd))
	for _, ev := range cliCommandEvents(cmd) {
		if ev.Kind != "activity" || deferred {
			continue
		}
		reportCLIEvent(ev)
	}
}

// reportCLICommandToClient sends the post-success signals: deferred activity
// (power-state changes only, now that the API accepted them) followed by the
// "data changed" refresh. The other activity events were already sent in
// PersistentPreRunE so a long --wait still lights up the client immediately.
func reportCLICommandToClient(g *globals, cmd *cobra.Command) {
	if !g.linkClient || g.dryRun || testing.Testing() {
		return
	}
	deferred := clientbridge.DeferredActivity(cliCommandPath(cmd))
	for _, ev := range cliCommandEvents(cmd) {
		switch {
		case ev.Kind == "activity" && deferred:
			reportCLIEvent(ev)
		case ev.Kind == "applied":
			reportCLIEvent(ev)
		}
	}
}

func cliCommandPath(cmd *cobra.Command) []string {
	path := strings.Fields(cmd.CommandPath())
	if len(path) < 2 {
		return nil
	}
	return path[1:]
}

func cliCommandEvents(cmd *cobra.Command) []clientbridge.Event {
	path := cliCommandPath(cmd)
	if len(path) == 0 {
		return nil
	}
	params := make(map[string]any)
	cmd.Flags().Visit(func(f *pflag.Flag) {
		if f.Changed {
			params[f.Name] = f.Value.String()
		}
	})
	return clientbridge.Describe(path, params)
}

func reportCLIEvent(ev clientbridge.Event) {
	if err := clientbridge.Report(context.Background(), ev); err != nil && os.Getenv("PMOCK_CLIENT_LINK_DEBUG") == "1" {
		fmt.Fprintf(os.Stderr, "clientbridge: report %s failed: %v\n", ev.Kind, err)
	}
}
