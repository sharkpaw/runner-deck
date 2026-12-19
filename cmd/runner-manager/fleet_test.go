package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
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
