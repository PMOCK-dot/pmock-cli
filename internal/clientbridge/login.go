package clientbridge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Login requests a single decision. Never replay a request or relay response data to the caller.
func Login(ctx context.Context) error {
	if !Enabled() {
		return fmt.Errorf("PMOCK client link disabled by %s", EnvLink)
	}
	info, err := discoverRuntime()
	if err != nil {
		return errors.New("open the PMOCK desktop client on this computer and sign in first")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("http://127.0.0.1:%d/auth/login", info.Port), strings.NewReader("{}"))
	if err != nil {
		return errors.New("cannot create PMOCK authorization request")
	}
	req.Header.Set("Authorization", "Bearer "+info.Token)
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 125 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("PMOCK authorization interrupted or timed out; check auth status before retrying")
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 || resp.StatusCode == 405 {
		return errors.New("update the PMOCK desktop client to use auth login")
	}
	if resp.StatusCode != http.StatusOK {
		return errors.New("PMOCK authorization unavailable; check that the desktop client is running and signed in")
	}
	var result struct {
		Status string `json:"status"`
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4097))
	if err != nil || len(data) > 4096 || json.Unmarshal(data, &result) != nil {
		return errors.New("invalid PMOCK authorization response")
	}
	switch result.Status {
	case "authorized":
		return nil
	case "denied":
		return errors.New("authorization declined in PMOCK")
	case "busy":
		return errors.New("another authorization request is pending in PMOCK")
	case "expired":
		return errors.New("PMOCK authorization expired")
	case "session_changed":
		return errors.New("check your PMOCK sign-in, team and selected API key, then retry")
	case "no_keys":
		return errors.New("create or enable an API key in PMOCK first")
	case "config_error":
		return errors.New("PMOCK cannot safely write the default CLI configuration; check the file, permissions and API base URL")
	default:
		return errors.New("PMOCK authorization failed; check the desktop client")
	}
}
