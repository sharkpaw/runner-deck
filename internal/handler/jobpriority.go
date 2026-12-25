package handler

import (
	"context"
	"log"
	"strconv"
	"strings"

	"github.com/sharkpaw/runner-deck/internal/config"
	"github.com/sharkpaw/runner-deck/internal/runner"
)

// jobContainerShares maps the label of each runner's job containers to the shares they should get.
// Only runners with a lowered priority that use the host's Docker are in it: with DinD the job
// containers live inside the DinD container, out of reach from here.
func jobContainerShares(cfg *config.Config) map[string]int {
	out := map[string]int{}
	if !cfg.Runners.ContainerMode {
		return out
	}
	for _, item := range cfg.Runners.Items {
		shares := cfg.ResourcesFor(item.Name).CPUShares()
		if shares == 0 || cfg.JobDockerBackendFor(item.Name) != "host-socket" {
			continue
		}
		if label := runner.JobContainerLabel(item.InstallPath(cfg.Runners.BasePath)); label != "" {
			out[label] = shares
		}
	}
	return out
}

// lowerJobContainers gives the containers GitHub's runner started for a job the CPU priority of
// their runner. They are siblings of the runner container, so its own shares do not cover them.
//
// A container that already has shares is left alone, whether the workflow or an earlier pass set
// them. Containers a job starts itself are not touched: nothing marks them as temporary, and a job
// that deploys to this server starts the very apps CI should give way to.
func lowerJobContainers(ctx context.Context, cfg *config.Config) {
	wanted := jobContainerShares(cfg)
	if len(wanted) == 0 {
		return
	}
	out, err := dockerRun(ctx, "ps", "--no-trunc", "--format", "{{.ID}} {{.Labels}}")
	if err != nil {
		return
	}
	sharesOf := map[string]int{}
	inspect := []string{"inspect", "--format", "{{.Id}} {{.HostConfig.CpuShares}}"}
	for _, line := range strings.Split(string(out), "\n") {
		id, labels, _ := strings.Cut(strings.TrimSpace(line), " ")
		for _, label := range strings.Split(labels, ",") {
			key, _, _ := strings.Cut(label, "=")
			if shares, ok := wanted[key]; ok {
				sharesOf[id] = shares
				inspect = append(inspect, id)
				break
			}
		}
	}
	if len(sharesOf) == 0 {
		return
	}
	// A container that ended meanwhile makes docker fail but still print the others.
	out, _ = dockerRun(ctx, inspect...)
	for _, line := range strings.Split(string(out), "\n") {
		id, current, _ := strings.Cut(strings.TrimSpace(line), " ")
		shares, ok := sharesOf[id]
		if !ok || current != "0" {
			continue
		}
		if out, err := dockerRunCombined(ctx, "update", "--cpu-shares", strconv.Itoa(shares), id); err != nil {
			log.Printf("warning: cannot lower the CPU priority of job container %.12s: %v: %s", id, err, strings.TrimSpace(string(out)))
		}
	}
}
