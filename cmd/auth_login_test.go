package cmd

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/PMOCK-dot/pmock-cli/internal/clientbridge"
	"github.com/PMOCK-dot/pmock-cli/internal/config"
	"github.com/PMOCK-dot/pmock-cli/internal/exitcode"
)

func desktopFixture(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for _, name := range []string{config.EnvConfigFile, config.EnvAccessKey, config.EnvSecretKey, config.EnvBaseURL} {
		t.Setenv(name, "")
	}
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	dir := filepath.Join(home, "mcp")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "runtime.json")
	if err := os.WriteFile(file, fmt.Appendf(nil, `{"port":%s,"token":"mcp-fixture","pid":7,"startedAt":"fixture"}`, strings.TrimPrefix(server.URL, "http://127.0.0.1:")), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(clientbridge.EnvRuntime, file)
}

func loginResult(t *testing.T, ctx context.Context, g *globals) (string, error) {
	t.Helper()
	cmd := newAuthCmd(g)
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"login"})
	err := cmd.ExecuteContext(ctx)
	return out.String(), err
}

func TestAuthLogin(t *testing.T) {
	for _, status := range []string{"authorized", "denied", "busy", "expired", "session_changed", "no_keys", "config_error", "secret-from-server"} {
		t.Run(status, func(t *testing.T) {
			desktopFixture(t, func(w http.ResponseWriter, r *http.Request) {
				data, _ := io.ReadAll(r.Body)
				if r.Method != "POST" || r.URL.Path != "/auth/login" || r.Header.Get("Authorization") != "Bearer mcp-fixture" || string(data) != "{}" {
					t.Errorf("invalid request: %s %s %q %q", r.Method, r.URL.Path, r.Header.Get("Authorization"), data)
				}
				fmt.Fprintf(w, `{"status":%q,"secret":"secret-from-server"}`, status)
			})
			out, err := loginResult(t, context.Background(), &globals{format: "json"})
			if (err == nil) != (status == "authorized") || err == nil && !strings.Contains(out, "authorized") || strings.Contains(out+fmt.Sprint(err), "secret-from-server") {
				t.Fatalf("bad login result %q, %v", out, err)
			}
			if _, err := os.Stat(config.Path()); !os.IsNotExist(err) {
				t.Fatal("CLI wrote the credentials")
			}
		})
	}
}

func TestLoginRejectsOverrides(t *testing.T) {
	desktopFixture(t, func(http.ResponseWriter, *http.Request) { t.Error("overridden config must not start authorization") })
	for _, key := range []string{config.EnvConfigFile, config.EnvAccessKey, config.EnvSecretKey, config.EnvBaseURL} {
		t.Setenv(key, "override")
		_, err := loginResult(t, context.Background(), &globals{})
		t.Setenv(key, "")
		if exitcode.CodeOf(err) != exitcode.Usage {
			t.Fatal(err)
		}
	}
	for _, g := range []*globals{{accessKey: "override"}, {secretKey: "override"}, {baseURL: "override"}, {dryRun: true}} {
		if _, err := loginResult(t, context.Background(), g); exitcode.CodeOf(err) != exitcode.Usage {
			t.Fatal(err)
		}
	}
}

func TestLoginNoRedirect(t *testing.T) {
	desktopFixture(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/auth/login" {
			t.Error("redirect followed")
		}
		http.Redirect(w, r, "/other", 307)
	})
	if _, err := loginResult(t, context.Background(), &globals{}); exitcode.CodeOf(err) != exitcode.Runtime {
		t.Fatal(err)
	}
}

func TestLoginCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	desktopFixture(t, func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		cancel()
		select {
		case <-r.Context().Done():
			close(done)
		case <-time.After(time.Second):
		}
	})
	if _, err := loginResult(t, ctx, &globals{}); err == nil {
		t.Fatal("unexpected success")
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("request still open")
	}
}

func TestMissingLoginHint(t *testing.T) {
	desktopFixture(t, func(http.ResponseWriter, *http.Request) { t.Error("status must not request authorization") })
	cmd := newAuthStatusCmd(&globals{format: "json"})
	cmd.SilenceErrors = true
	cmd.SilenceUsage = true
	cmd.SetArgs([]string{})
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "pmock-cli auth login") {
		t.Fatalf("expected desktop authorization hint, got %v", err)
	}
}
