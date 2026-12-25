package runner

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
)

// JobContainerLabel returns the label key GitHub's runner puts on every container it starts for a
// job (`container:`, `services:` and Docker actions). It is the only mark that says which runner a
// container on the host belongs to; what a job starts itself with docker run, compose or buildx has
// none. Empty when the runner is not registered.
//
// This repeats DockerCommandManager.Initialize in actions/runner: the first 6 hex digits of the
// SHA-256 of the lowercased .runner file, read as text and therefore without its byte order mark.
// Should GitHub change it, nothing matches any more and those containers simply keep normal priority.
func JobContainerLabel(installDir string) string {
	raw, err := os.ReadFile(filepath.Join(installDir, ".runner"))
	if err != nil {
		return ""
	}
	text := strings.ToLower(string(bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))))
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])[:6]
}
