package scraper

import (
	"os/exec"
	"strings"
)

func NodeWorkerStatus() string {
	path, err := exec.LookPath("node")
	if err != nil { return "ausente" }
	cmd := exec.Command(path, "--version")
	out, err := cmd.Output()
	if err != nil { return "indisponível" }
	return strings.TrimSpace(string(out))
}
