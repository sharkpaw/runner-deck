package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/sharkpaw/runner-deck/internal/atomicfile"
	"github.com/sharkpaw/runner-deck/internal/config"
	"github.com/sharkpaw/runner-deck/internal/handler"
	"github.com/sharkpaw/runner-deck/internal/mcp"
)

// A device can only report its own inventory and receive one short-lived action
// for an existing runner. It never receives a GitHub token or a shell command.
type fleetRunner struct {
	Name    string `json:"name"`
	Target  string `json:"target"`
	Running bool   `json:"running"`
	Status  string `json:"status"`
	Busy    *bool  `json:"github_busy,omitempty"`
}
type fleetReport struct {
	Platform string        `json:"platform"`
	Runners  []fleetRunner `json:"runners"`
}
type fleetAction struct {
	Runner string    `json:"runner"`
	Action string    `json:"action"`
	Until  time.Time `json:"until"`
}
type fleetDevice struct {
	ID       string       `json:"id"`
	Name     string       `json:"name"`
	Digest   string       `json:"digest"`
	EnrollBy time.Time    `json:"enroll_by"`
	Report   fleetReport  `json:"-"`
	Seen     time.Time    `json:"-"`
	Pending  *fleetAction `json:"-"`
}
type fleetHub struct {
	mu      sync.Mutex
	path    string
	devices map[string]*fleetDevice
}

func newFleet(path string) *fleetHub {
	h := &fleetHub{path: path, devices: make(map[string]*fleetDevice)}
	if path != "" {
		data, err := os.ReadFile(path)
		if err == nil {
			err = json.Unmarshal(data, &h.devices)
		}
		if (err != nil && !errors.Is(err, os.ErrNotExist)) || h.devices == nil {
			h.devices = nil
		}
	}
	return h
}
func (h *fleetHub) save() error {
	if h.path == "" {
		return nil
	}
	data, err := json.Marshal(h.devices)
	if err != nil {
		return err
	}
	return atomicfile.WriteFile(h.path, data, 0600)
}
func deviceHash(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}
func (h *fleetHub) register(e *echo.Echo) {
	guard := func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if !authEnabled() || h.devices == nil {
				return echo.NewHTTPError(503, "fleet unavailable")
			}
			c.Response().Header().Set("Cache-Control", "no-store")
			return next(c)
		}
	}
	e.GET("/api/devices", h.list, guard)
	e.POST("/api/devices", h.add, guard)
	e.PUT("/api/devices/:id", h.rename, guard)
	e.DELETE("/api/devices/:id", h.remove, guard)
	e.POST("/api/devices/:id/action", h.queue, guard)
	e.POST("/api/device-sync", h.syncDevice, guard)
}
func (h *fleetHub) list(c echo.Context) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	ids := make([]string, 0, len(h.devices))
	for id := range h.devices {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	result := make([]map[string]any, 0, len(ids))
	for _, id := range ids {
		d := h.devices[id]
		result = append(result, map[string]any{"id": id, "name": d.Name, "platform": d.Report.Platform, "runners": d.Report.Runners, "seen": d.Seen, "online": time.Since(d.Seen) < 30*time.Second, "paired": d.EnrollBy.IsZero(), "expired": !d.EnrollBy.IsZero() && time.Now().After(d.EnrollBy), "pending": d.Pending != nil && time.Now().Before(d.Pending.Until)})
	}
	return c.JSON(200, result)
}
func (h *fleetHub) add(c echo.Context) error {
	var req struct {
		Name string `json:"name"`
	}
	if json.NewDecoder(io.LimitReader(c.Request().Body, 1024)).Decode(&req) != nil || strings.TrimSpace(req.Name) == "" || len(req.Name) > 100 {
		return echo.NewHTTPError(400)
	}
	key := rand.Text()
	id := rand.Text()
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.devices) >= 256 {
		return echo.NewHTTPError(409)
	}
	h.devices[id] = &fleetDevice{ID: id, Name: strings.TrimSpace(req.Name), Digest: deviceHash(key), EnrollBy: time.Now().Add(10 * time.Minute)}
	if h.save() != nil {
		delete(h.devices, id)
		return echo.NewHTTPError(500)
	}
	return c.JSON(201, map[string]string{"pair": id + "." + key})
}
func (h *fleetHub) rename(c echo.Context) error {
	var req struct {
		Name string `json:"name"`
	}
	if json.NewDecoder(io.LimitReader(c.Request().Body, 1024)).Decode(&req) != nil || strings.TrimSpace(req.Name) == "" || len(req.Name) > 100 {
		return echo.NewHTTPError(400)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	d := h.devices[c.Param("id")]
	if d == nil {
		return echo.NewHTTPError(404)
	}
	old := d.Name
	d.Name = strings.TrimSpace(req.Name)
	if h.save() != nil {
		d.Name = old
		return echo.NewHTTPError(500)
	}
	return c.NoContent(204)
}

func (h *fleetHub) remove(c echo.Context) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	id := c.Param("id")
	d := h.devices[id]
	if d == nil {
		return echo.NewHTTPError(404)
	}
	delete(h.devices, id)
	if h.save() != nil {
		h.devices[id] = d
		return echo.NewHTTPError(500)
	}
	return c.NoContent(204)
}
func permitted(runners []fleetRunner, a fleetAction) bool {
	if !config.IsSafeRunnerNameOrPath(a.Runner) || a.Runner == "." || strings.ContainsAny(a.Runner, "?#%") {
		return false
	}
	for _, r := range runners {
		if r.Name != a.Runner {
			continue
		}
		return (a.Action == "start" && !r.Running && r.Status == "installed") || (a.Action == "stop" && r.Running && (r.Busy == nil || !*r.Busy))
	}
	return false
}
func (h *fleetHub) queue(c echo.Context) error {
	var a fleetAction
	if json.NewDecoder(io.LimitReader(c.Request().Body, 2048)).Decode(&a) != nil {
		return echo.NewHTTPError(400)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	d := h.devices[c.Param("id")]
	if d == nil {
		return echo.NewHTTPError(404)
	}
	if time.Since(d.Seen) >= 30*time.Second || (d.Pending != nil && time.Now().Before(d.Pending.Until)) || !permitted(d.Report.Runners, a) {
		return echo.NewHTTPError(409)
	}
	a.Until = time.Now().Add(25 * time.Second)
	d.Pending = &a
	return c.NoContent(202)
}
func (h *fleetHub) syncDevice(c echo.Context) error {
	// The only route accepting a device credential. A pairing code converts
	// once to a new device credential, even if the code was copied elsewhere.
	id, secret, ok := strings.Cut(bearerToken(c.Request()), ".")
	if !ok || len(secret) > 128 {
		return echo.NewHTTPError(401)
	}
	var report fleetReport
	if json.NewDecoder(io.LimitReader(c.Request().Body, 256<<10)).Decode(&report) != nil || len(report.Runners) > 512 || len(report.Platform) > 80 {
		return echo.NewHTTPError(400)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	d := h.devices[id]
	if d == nil || d.Digest != deviceHash(secret) {
		return echo.NewHTTPError(401)
	}
	if !d.EnrollBy.IsZero() {
		if time.Now().After(d.EnrollBy) {
			return echo.NewHTTPError(401)
		}
		key := rand.Text()
		old := *d
		d.Digest = deviceHash(key)
		d.EnrollBy = time.Time{}
		if h.save() != nil {
			*d = old
			return echo.NewHTTPError(500)
		}
		return c.JSON(200, map[string]string{"device": id + "." + key})
	}
	d.Report = report
	d.Seen = time.Now()
	a := d.Pending
	d.Pending = nil
	if a != nil && time.Now().Before(a.Until) && permitted(report.Runners, *a) {
		return c.JSON(200, a)
	}
	return c.JSON(200, struct{}{})
}

// Outbound-only connector. Non-desktop installations can supply the paired
// device credential through a service secret instead of using the desktop.
func syncFleet(ctx context.Context, call mcp.Caller, origin, credential string, client *http.Client) error {
	status, body, err := call(ctx, "GET", "/api/runners", nil)
	var report fleetReport
	if err != nil || status != 200 || json.Unmarshal(body, &report) != nil {
		return errors.New("runner list unavailable")
	}
	report.Platform = runtime.GOOS + " / " + runtime.GOARCH
	payload, _ := json.Marshal(report)
	req, err := http.NewRequestWithContext(ctx, "POST", origin+"/api/device-sync", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+credential)
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != 200 {
		return errors.New("sync rejected")
	}
	var a fleetAction
	if json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&a) != nil {
		return errors.New("invalid response")
	}
	if a.Action == "" {
		return nil
	}
	if !permitted(report.Runners, a) || time.Until(a.Until) <= 0 || time.Until(a.Until) > time.Minute {
		return errors.New("action refused")
	}
	status, _, err = call(ctx, "POST", "/api/runners/"+url.PathEscape(a.Runner)+"/"+a.Action, nil)
	if err != nil || status < 200 || status >= 300 {
		return errors.New("action failed")
	}
	return nil
}
func runFleet(ctx context.Context, e *echo.Echo) {
	if os.Getenv("RUNNER_DECK_LINK_PIPE") != "1" {
		pollFleet(ctx, e, os.Getenv("RUNNER_DECK_HUB"), os.Getenv("RUNNER_DECK_DEVICE_TOKEN"))
		return
	}
	readFleetLinks(ctx, e, os.Stdin)
}

func readFleetLinks(ctx context.Context, e *echo.Echo, input io.Reader) {
	// The desktop sends a new credential or an unlink over an inherited pipe.
	// Nothing is exposed to the web UI or the environment of a workflow job.
	scan := bufio.NewScanner(input)
	var stop context.CancelFunc
	for scan.Scan() {
		if stop != nil {
			stop()
		}
		var link struct{ Origin, Token string }
		if json.Unmarshal(scan.Bytes(), &link) != nil || link.Token == "" {
			continue
		}
		var child context.Context
		child, stop = context.WithCancel(ctx)
		go pollFleet(child, e, link.Origin, link.Token)
	}
	if stop != nil {
		stop()
	}
}
func pollFleet(ctx context.Context, e *echo.Echo, origin, token string) {
	origin = strings.TrimRight(origin, "/")
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || token == "" {
		return
	}
	client := &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	call := apiCaller(e)
	for {
		if err := syncFleet(ctx, call, origin, token, client); err != nil && ctx.Err() == nil {
			log.Printf("[devices] %s", "unable to synchronize with the hub")
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(8 * time.Second):
		}
	}
}
func registerFleet(e *echo.Echo) {
	path := ""
	if handler.ConfigPath != "" {
		path = filepath.Join(filepath.Dir(handler.ConfigPath), "devices.json")
	}
	newFleet(path).register(e)
}
