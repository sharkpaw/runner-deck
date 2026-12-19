package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
)

func TestFleetPairAndControl(t *testing.T) {
	user := rand.Text()
	pass := rand.Text()
	t.Setenv("BASIC_AUTH_USER", user)
	t.Setenv("BASIC_AUTH_PASSWORD", pass)
	path := filepath.Join(t.TempDir(), "devices.json")
	var hub *fleetHub
	setup := func() *echo.Echo {
		e := echo.New()
		auth, _ := basicAuthMiddleware()
		e.Use(auth)
		hub = newFleet(path)
		hub.register(e)
		return e
	}
	e := setup()
	request := func(method, path, body, token string, want int) string {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if token == "admin" {
			req.SetBasicAuth(user, pass)
		} else if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		e.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s %s got %d, want %d", method, path, w.Code, want)
		}
		return w.Body.String()
	}
	key := func(body, k string) string {
		var m map[string]string
		if json.Unmarshal([]byte(body), &m) != nil || m[k] == "" {
			t.Fatal("missing response field")
		}
		return m[k]
	}
	const list = "/api/devices"
	const sync = "/api/device-sync"
	request("GET", list, "", "", 401)
	request("POST", sync, "{}", "", 401)
	pair := key(request("POST", list, `{"name":"studio"}`, "admin", 201), "pair")
	token := key(request("POST", sync, "{}", pair, 200), "device")
	request("POST", sync, "{}", pair, 401)
	if b, _ := os.ReadFile(path); strings.Contains(string(b), token) || strings.Contains(string(b), pair) {
		t.Fatal("credential persisted")
	}
	e = setup()
	id, _, _ := strings.Cut(token, ".")
	target := list + "/" + id
	request("PUT", target, `{"name":"new"}`, "", 401)
	request("PUT", target, `{"name":"  "}`, "admin", 400)
	request("PUT", target, `{"name":"Studio Mac"}`, "admin", 204)
	e = setup()
	if hub.devices[id].Name != "Studio Mac" {
		t.Fatal("device rename lost")
	}
	start := `{"runner":"ios","action":"start"}`
	request("POST", target+"/action", start, "admin", 409)
	server := httptest.NewTLSServer(e)
	defer server.Close()
	starts := 0
	local := func(_ context.Context, method, path string, _ []byte) (int, []byte, error) {
		if method == "GET" && path == "/api/runners" {
			return 200, []byte(`{"runners":[{"name":"ios","target":"org/repo","status":"installed","path":"private-location"}]}`), nil
		}
		if method != "POST" || path != "/api/runners/ios/start" {
			t.Fatal("unexpected operation")
		}
		starts++
		return 200, nil, nil
	}
	tick := func() {
		if err := syncFleet(context.Background(), local, server.URL, token, server.Client()); err != nil {
			t.Fatal(err)
		}
	}
	tick()
	data := request("GET", list, "", "admin", 200)
	if !strings.Contains(data, "org/repo") || strings.Contains(data, "private-location") || strings.Contains(data, "digest") {
		t.Fatal("incorrect inventory")
	}
	request("POST", target+"/action", `{"runner":"ios","action":"remove"}`, "admin", 409)
	request("POST", target+"/action", start, "admin", 202)
	request("POST", target+"/action", start, "admin", 409)
	tick()
	tick()
	if starts != 1 {
		t.Fatal("expected exactly one start")
	}
	hub.devices[id].Seen = time.Now().Add(-time.Minute)
	request("POST", target+"/action", start, "admin", 409)
	request("DELETE", target, "", "admin", 204)
	request("POST", sync, "{}", token, 401)
}

func TestFleetOnlyExistingIdleRunners(t *testing.T) {
	busy := true
	runners := []fleetRunner{{Name: "mac", Running: true, Busy: &busy}}
	stop := fleetAction{Runner: "mac", Action: "stop"}
	if permitted(runners, stop) {
		t.Fatal("busy")
	}
	busy = false
	if !permitted(runners, stop) {
		t.Fatal("idle stop blocked")
	}
	for _, name := range []string{"other", "../mac", "a?b", "a%2fb", "."} {
		if permitted([]fleetRunner{{Name: "mac", Running: true}}, fleetAction{Runner: name, Action: "stop"}) {
			t.Fatal(name)
		}
	}
}

func TestFleetUnavailableAndFailedWrites(t *testing.T) {
	t.Setenv("BASIC_AUTH_PASSWORD", rand.Text())
	dir := t.TempDir()
	file := filepath.Join(dir, "devices.json")
	if err := os.WriteFile(file, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	h := newFleet(file)
	e := echo.New()
	h.register(e)
	check := func(method, path, body string, want int) {
		t.Helper()
		w := httptest.NewRecorder()
		e.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		if w.Code != want {
			t.Fatalf("%s %s: got %d, want %d", method, path, w.Code, want)
		}
	}
	const base = "/api/devices"
	check("GET", base, "", 503)
	h.devices = make(map[string]*fleetDevice)
	check("POST", base, `{"name":"  "}`, 400)
	check("PUT", base+"/absent", `{"name":"new"}`, 404)
	check("DELETE", base+"/absent", "", 404)
	check("POST", base+"/absent/action", "{", 400)
	check("POST", base+"/absent/action", "{}", 404)
	// A directory cannot be replaced by the atomic JSON file.
	h.path = dir
	check("POST", base, `{"name":"studio"}`, 500)
	if len(h.devices) != 0 {
		t.Fatal("failed enrollment was retained")
	}
	h.devices["a"] = &fleetDevice{ID: "a", Name: "original"}
	check("PUT", base+"/a", `{"name":"new"}`, 500)
	check("DELETE", base+"/a", "", 500)
	if d := h.devices["a"]; d == nil || d.Name != "original" {
		t.Fatal("write failure changed inventory")
	}
	h.path = ""
	check("POST", base, `{"name":"studio"}`, 201)
	for len(h.devices) < 256 {
		id := rand.Text()
		h.devices[id] = &fleetDevice{ID: id}
	}
	check("POST", base, `{"name":"extra"}`, 409)
}

func TestFleetRejectsInvalidResponses(t *testing.T) {
	for _, test := range []struct {
		code int
		body string
	}{
		{401, "{}"}, {200, "{"}, {200, `{"runner":"unknown","action":"start"}`},
		{200, `{"runner":"ios","action":"start","until":"2000-01-01T00:00:00Z"}`},
	} {
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(test.code)
			_, _ = w.Write([]byte(test.body))
		}))
		local := func(_ context.Context, method, path string, _ []byte) (int, []byte, error) {
			if method != "GET" || path != "/api/runners" {
				t.Fatal("unexpected local action")
			}
			return 200, []byte(`{"runners":[{"name":"ios","status":"installed"}]}`), nil
		}
		err := syncFleet(t.Context(), local, server.URL, rand.Text(), server.Client())
		server.Close()
		if err == nil {
			t.Fatalf("accepted invalid response %d %q", test.code, test.body)
		}
	}
}

func TestDesktopFleetLinkLifecycle(t *testing.T) {
	// A missing local inventory must never trigger outbound traffic. Cancellation
	// should interrupt the eight-second wait when the pipe changes or closes.
	e := echo.New()
	first := make(chan context.Context, 2)
	e.GET("/api/runners", func(c echo.Context) error {
		first <- c.Request().Context()
		return c.NoContent(http.StatusServiceUnavailable)
	})
	r, w := io.Pipe()
	defer func() { _ = w.Close(); _ = r.Close() }()
	done := make(chan struct{})
	go func() { defer close(done); readFleetLinks(t.Context(), e, r) }()
	send := func() {
		t.Helper()
		if err := json.NewEncoder(w).Encode(map[string]string{"origin": "https://hub.example", "token": rand.Text()}); err != nil {
			t.Fatal(err)
		}
	}
	expect := func() {
		t.Helper()
		select {
		case ctx := <-first:
			select {
			case <-ctx.Done():
			case <-time.After(3 * time.Second):
				t.Fatal("poll not cancelled")
			}
		case <-time.After(3 * time.Second):
			t.Fatal("poll not started")
		}
	}
	send()
	if _, err := io.WriteString(w, "{}\n"); err != nil {
		t.Fatal(err)
	}
	expect()
	send()
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	expect()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("reader blocked after EOF")
	}
}
