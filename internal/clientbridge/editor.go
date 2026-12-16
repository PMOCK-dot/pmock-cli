package clientbridge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// EditorResult keeps image payloads separate from text through the CLI and MCP transports.
type EditorResult struct {
	Content []EditorContent `json:"content"`
	IsError bool            `json:"isError,omitempty"`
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
		return result, fmt.Errorf("PMOCK client link disabled by %s", EnvLink)
	}
	info, err := currentRuntime()
	if err != nil {
		return result, errors.New("open the PMOCK desktop client and enable AI collaboration in the RPA editor")
	}
	if params == nil {
		params = map[string]any{}
	}
	payload := map[string]any{"name": name, "arguments": params}
	if describe {
		payload = map[string]any{"name": "describe", "tool": name}
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return result, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("http://127.0.0.1:%d/rpa/editor/call", info.Port), bytes.NewReader(data))
	if err != nil {
		return result, err
	}
	req.Header.Set("Authorization", "Bearer "+info.Token)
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
	if err := json.NewDecoder(io.LimitReader(res.Body, 32<<20)).Decode(&result); err != nil || len(result.Content) == 0 {
		return EditorResult{}, errors.New("invalid PMOCK editor response")
	}
	for _, part := range result.Content {
		if part.Type != "text" && (part.Type != "image" || len(part.Data) == 0 || part.MIMEType == "") {
			return EditorResult{}, errors.New("unsupported PMOCK editor content")
		}
	}
	return result, nil
}
