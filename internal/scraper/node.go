package scraper

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"strings"
)

type nodeRequest struct {
	ID  string `json:"id"`
	Op  string `json:"op"`
	URL string `json:"url"`
	HTML string `json:"html"`
}

type nodeResponse struct {
	OK bool `json:"ok"`
	Error string `json:"error"`
	Result json.RawMessage `json:"result"`
}

func NodeWorkerStatus() string {
	path, err := exec.LookPath("node")
	if err != nil { return "ausente" }
	cmd := exec.Command(path, "--version")
	out, err := cmd.Output()
	if err != nil { return "indisponível" }
	return strings.TrimSpace(string(out))
}

// InspectDOM delegates DOM inspection to the Node.js worker. The worker does
// not load or execute remote scripts; it only parses the fetched HTML.
func (c *Client) InspectDOM(ctx context.Context, raw string) (json.RawMessage, error) {
	body, _, err := c.get(ctx, raw)
	if err != nil { return nil, err }
	return runNode(ctx, nodeRequest{ID: "1", Op: "inspect-dom", URL: raw, HTML: string(body)})
}

func runNode(ctx context.Context, request nodeRequest) (json.RawMessage, error) {
	nodePath, err := exec.LookPath("node")
	if err != nil { return nil, errors.New("Node.js não encontrado; instale Node.js 22 ou superior") }
	worker := os.Getenv("SCRAPER_NODE_WORKER")
	if worker == "" { worker = "node/src/worker.js" }
	payload, err := json.Marshal(request)
	if err != nil { return nil, err }
	cmd := exec.CommandContext(ctx, nodePath, worker)
	cmd.Stdin = bytes.NewReader(append(payload, '\n'))
	output, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) { return nil, errors.New(strings.TrimSpace(string(exitErr.Stderr))) }
		return nil, err
	}
	var response nodeResponse
	if err := json.Unmarshal(output, &response); err != nil { return nil, err }
	if !response.OK { return nil, errors.New(response.Error) }
	return response.Result, nil
}
