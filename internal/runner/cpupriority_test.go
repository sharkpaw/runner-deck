package runner

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sharkpaw/runner-deck/internal/config"
)

// fakeDockerWithShares answers both kinds of inspect: the full one, and the one that asks for shares.
func fakeDockerWithShares(t *testing.T, facts, shares string) string {
	t.Helper()
	fakeDocker(t, facts) // shortens the Agent wait
	return fakeDockerProgram(t, "case \"$*\" in\n*CpuShares*) "+shares+";;\ninspect*) cat <<'JSON'\n"+facts+"\nJSON\n;;\nimage*) echo sha256:aaa;;\nesac\nexit 0")
}

func TestCPUPriority_SurvivesRecreate(t *testing.T) {
	cfg, dir := driftTestConfig(t, "host-socket")
	cfg.Runners.Resources = config.ResourceLimits{CPUPriority: config.CPUPriorityLow}
	running := strings.ReplaceAll(stoppedHostSocketInspect(dir), `"Running": false`, `"Running": true`)
	calls := fakeDocker(t, running)
	_ = RecreateRunnerContainer(context.Background(), cfg, "a", dir)
	got := dockerCalls(t, calls)
	_, create, found := strings.Cut(got, "rm -f github-runner-a\n")
	if !found || !strings.Contains(create, "create --name github-runner-a") || !strings.Contains(create, "--cpu-shares 128") {
		t.Fatalf("the new container lost its priority:\n%s", got)
	}
}

func TestCPUPriority_AppliedToRunningContainerOnStart(t *testing.T) {
	for _, tc := range []struct{ name, priority, shares, want string }{
		{"lowered", config.CPUPriorityLowest, "echo 0", "--cpu-shares 32"},
		{"back to normal", config.CPUPriorityNormal, "echo 128", "--cpu-shares 1024"},
		{"already normal", config.CPUPriorityNormal, "echo 0", ""},
		{"already reset", config.CPUPriorityNormal, "echo 1024", ""},
		{"docker does not say", config.CPUPriorityNormal, "exit 1", ""},
		{"nobody chose, so a value set by hand stays", "", "echo 128", ""},
	} {
		cfg, dir := driftTestConfig(t, "host-socket")
		cfg.Runners.Resources = config.ResourceLimits{CPUs: "2", CPUPriority: tc.priority}
		running := strings.ReplaceAll(stoppedHostSocketInspect(dir), `"Running": false`, `"Running": true`)
		calls := fakeDockerWithShares(t, running, tc.shares)
		_ = StartRunnerContainer(context.Background(), cfg, "a", dir)
		got := readCalls(t, calls)
		if !strings.Contains(got, "--cpus 2") {
			t.Errorf("%s: the other limits were not applied:\n%s", tc.name, got)
		}
		if tc.want == "" && strings.Contains(got, "--cpu-shares") || !strings.Contains(got, tc.want) {
			t.Errorf("%s: want %q, got:\n%s", tc.name, tc.want, got)
		}
	}
}

// Taking a runner's own priority away while there is no default must bring it back to normal.
func TestUpdateContainerLimits_ClearedPriorityGoesBackToNormal(t *testing.T) {
	cfg, dir := driftTestConfig(t, "host-socket")
	for shares, want := range map[string]string{"echo 128": "update --cpu-shares 1024 github-runner-a", "echo 0": ""} {
		calls := fakeDockerWithShares(t, stoppedHostSocketInspect(dir), shares)
		if err := UpdateContainerLimits(context.Background(), cfg, "a"); err != nil {
			t.Fatal(err)
		}
		got := readCalls(t, calls)
		if want == "" && strings.Contains(got, "update ") || !strings.Contains(got, want) {
			t.Errorf("%s: want %q, got:\n%s", shares, want, got)
		}
	}
}

func TestJobContainerLabel(t *testing.T) {
	dir := t.TempDir()
	if got := JobContainerLabel(dir); got != "" {
		t.Errorf("unregistered runner has label %q", got)
	}
	// GitHub's runner writes the file with a byte order mark and hashes the lowercased text without it.
	if err := os.WriteFile(filepath.Join(dir, ".runner"), []byte("\xef\xbb\xbf{\"agentId\": 7, \"agentName\": \"A\"}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := JobContainerLabel(dir); got != "3fc1a5" { // printf '{"agentid": 7, "agentname": "a"}' | sha256sum
		t.Errorf("label = %q", got)
	}
}
