package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/sharkpaw/runner-deck/internal/config"
	"github.com/sharkpaw/runner-deck/internal/runner"
)

func jobPriorityConfig(t *testing.T, priority, backend string) (*config.Config, string) {
	t.Helper()
	base := t.TempDir()
	if err := os.MkdirAll(filepath.Join(base, "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "a", ".runner"), []byte(`{"agentId": 7}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Runners: config.RunnersConfig{
		BasePath: base, ContainerMode: true, JobDockerBackend: backend,
		Resources: config.ResourceLimits{CPUPriority: priority},
		Items:     []config.RunnerItem{{Name: "a"}, {Name: "unregistered"}},
	}}
	return cfg, runner.JobContainerLabel(filepath.Join(base, "a"))
}

func TestLowerJobContainers(t *testing.T) {
	cfg, label := jobPriorityConfig(t, config.CPUPriorityLow, "host-socket")
	stubDocker(t, func(args ...string) ([]byte, error) {
		if args[0] == "ps" {
			return []byte("service x=1," + label + "=\nchosen " + label + "=\nended " + label + "=\n" +
				"app com.docker.compose.project=shop\nvalue note=" + label + "\nplain \n"), nil
		}
		asked := strings.Join(args[3:], " ")
		if asked != "service chosen ended" {
			t.Errorf("asked about containers of others: %s", asked)
		}
		return []byte("service 0\nchosen 512\n"), errors.New("no such object: ended")
	})
	var updates []string
	orig := dockerRunCombined
	t.Cleanup(func() { dockerRunCombined = orig })
	dockerRunCombined = func(_ context.Context, args ...string) ([]byte, error) {
		updates = append(updates, strings.Join(args, " "))
		return []byte("refused"), errors.New("exit 1") // only logged
	}
	lowerJobContainers(context.Background(), cfg)
	if got := strings.Join(updates, ";"); got != "update --cpu-shares 128 service" {
		t.Errorf("updates = %q", got)
	}
}

func TestLowerJobContainers_LeavesDockerAlone(t *testing.T) {
	calls := 0
	stubDocker(t, func(...string) ([]byte, error) { calls++; return nil, errors.New("down") })
	for _, tc := range [][2]string{{"", "host-socket"}, {config.CPUPriorityNormal, "host-socket"}, {config.CPUPriorityLow, "dind"}, {config.CPUPriorityLow, "none"}} {
		cfg, _ := jobPriorityConfig(t, tc[0], tc[1])
		lowerJobContainers(context.Background(), cfg)
	}
	cfg, _ := jobPriorityConfig(t, config.CPUPriorityLow, "host-socket")
	cfg.Runners.ContainerMode = false
	lowerJobContainers(context.Background(), cfg)
	if calls != 0 {
		t.Errorf("docker was called %d times", calls)
	}
	cfg.Runners.ContainerMode = true
	lowerJobContainers(context.Background(), cfg)
	if calls != 1 {
		t.Errorf("a failed listing must end the pass, calls = %d", calls)
	}
}

func TestCPUPriority_SettingsAPI(t *testing.T) {
	load := writeWatchConfig(t, false)
	cfg, err := load()
	if err != nil {
		t.Fatal(err)
	}
	orig := ConfigPath
	ConfigPath = filepath.Join(cfg.Runners.BasePath, "config.yaml")
	t.Cleanup(func() { ConfigPath = orig })
	if got := systemLimitsOf(cfg).CPUPriority; got != config.CPUPriorityNormal {
		t.Errorf("a config without the field shows %q", got)
	}
	put := func(body string, runnerName string) error {
		req := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		c := echo.New().NewContext(req, httptest.NewRecorder())
		if runnerName == "" {
			return UpdateResourceLimits(c)
		}
		c.SetParamNames("name")
		c.SetParamValues(runnerName)
		return UpdateRunner(c)
	}
	priorities := func() string {
		t.Helper()
		cfg, err := load()
		if err != nil {
			t.Fatal(err)
		}
		return cfg.Runners.Resources.CPUPriority + "/" + cfg.Runners.Items[0].CPUPriority
	}
	const target = `"target_type":"repo","target":"o/r"`
	for _, step := range []struct {
		body, runner, want string
		refused            bool
	}{
		{`{"cpus":"2","memory":"4g"}`, "", "/", false},
		{`{"cpus":"2","memory":"4g","cpu_priority":"low"}`, "", "low/", false},
		{`{"cpus":"2","memory":"4g","cpu_priority":"high"}`, "", "low/", true},
		{`{"cpus":"3","memory":"4g"}`, "", "low/", false},
		{`{` + target + `,"cpu_priority":"lowest"}`, "a", "low/lowest", false},
		{`{` + target + `,"cpu_priority":"2"}`, "a", "low/lowest", true},
		{`{` + target + `,"cpu_priority":""}`, "a", "low/", false},
	} {
		if err := put(step.body, step.runner); (err != nil) != step.refused {
			t.Errorf("%s: err = %v", step.body, err)
		}
		if got := priorities(); got != step.want {
			t.Errorf("%s: saved %q, want %q", step.body, got, step.want)
		}
	}
}
