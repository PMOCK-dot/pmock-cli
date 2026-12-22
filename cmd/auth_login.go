package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/PMOCK-dot/pmock-cli/internal/clientbridge"
	"github.com/PMOCK-dot/pmock-cli/internal/config"
	"github.com/PMOCK-dot/pmock-cli/internal/exitcode"
)

func newAuthLoginCmd(g *globals) *cobra.Command {
	return &cobra.Command{
		Use:   "login",
		Short: "Request authorization in the PMOCK desktop client",
		Long: `Open and sign in to PMOCK on this computer first. Select a team key and
approve the request in PMOCK within two minutes. PMOCK writes the shared
CLI/MCP configuration to ~/.pmock-cli/config.json. Only the result is returned.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if g.dryRun || g.accessKey != "" || g.secretKey != "" || g.baseURL != "" {
				return exitcode.Usagef("auth login does not support --dry-run, --access-key, --secret-key or --base-url")
			}
			for _, name := range []string{config.EnvConfigFile, config.EnvAccessKey, config.EnvSecretKey, config.EnvBaseURL} {
				if strings.TrimSpace(os.Getenv(name)) != "" {
					return exitcode.Usagef("unset %s before authorizing the default CLI configuration", name)
				}
			}
			fmt.Fprintln(cmd.ErrOrStderr(), "Waiting for approval in the PMOCK desktop client (up to 2 minutes)…")
			if err := clientbridge.Login(cmd.Context()); err != nil {
				return exitcode.Runtimef("%v", err)
			}
			return renderData(cmd, g, 200, "OK", map[string]string{"status": "authorized"})
		},
	}
}
