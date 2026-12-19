package handler

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func isolateRegistrationQueue(t *testing.T) {
	t.Helper()
	oldQueue, oldScript := registrationQueue, installRunnerScriptPath
	installRunnerScriptPath = filepath.Join(t.TempDir(), "no-docker-installer")
	registrationQueue = make(chan registrationJob, 2)
	t.Cleanup(func() {
		registrationQueue, installRunnerScriptPath = oldQueue, oldScript
	})
}

// Run the embedded installer offline. Only the HTTP download and the GitHub binaries are fixtures.
func TestDesktopInstallFromQuickAddAndSavedRow(t *testing.T) {
	for _, retry := range []bool{false, true} {
		t.Run(fmt.Sprintf("retry=%t", retry), func(t *testing.T) {
			cfg := behaviorConfig(t)
			isolateRegistrationQueue(t)
			tmp := t.TempDir()
			writeScript(t, filepath.Join(tmp, "config.sh"), `[ "$1" = "--url" ] && [ "$2" = "https://github.com/example" ] || exit 1
[ "$6" = "--name" ] && [ "$7" = "mac" ] && [ "$9" = "ios" ] || exit 2
touch .runner`)
			writeScript(t, filepath.Join(tmp, "run.sh"), "touch started")
			archive := filepath.Join(tmp, "fixture.tar.gz")
			if out, err := exec.Command("tar", "czf", archive, "-C", tmp, "config.sh", "run.sh").CombinedOutput(); err != nil {
				t.Fatalf("%v %s", err, out)
			}
			b, err := os.ReadFile(archive)
			if err != nil {
				t.Fatal(err)
			}
			t.Setenv("RUNNER_VERSION", "1.2.3")
			t.Setenv("RUNNER_SHA256", fmt.Sprintf("%x", sha256.Sum256(b)))
			t.Setenv("FIXTURE_ARCHIVE", archive)
			writeScript(t, filepath.Join(tmp, "curl"), `while [ "$#" -gt 0 ]; do
    if [ "$1" = "-o" ]; then cp "$FIXTURE_ARCHIVE" "$2"; exit $?; fi
    shift
done
exit 1`)
			t.Setenv("PATH", tmp+string(os.PathListSeparator)+os.Getenv("PATH"))
			const body = `{"name":"mac","path":"custom","target_type":"org","target":"example","labels":["ios"]`
			const token = `,"registration_token":"fixture"}`
			dir := filepath.Join(cfg.Runners.BasePath, "custom")
			t.Cleanup(func() { registering.Delete(dir) })
			if retry {
				if rec := behaviorCall(AddRunner, "", body+"}"); rec.Code != 200 || len(registrationQueue) != 0 {
					t.Fatal(rec.Body.String())
				}
			}
			before, _ := os.ReadFile(ConfigPath)
			rec := behaviorCall(RegisterRunner, "mac", `{"target":"example"`+token)
			if !retry {
				if rec.Code != 404 {
					t.Fatal(rec.Code)
				}
				rec = behaviorCall(AddRunner, "", body+token)
			}
			if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"queued":true`) || strings.Contains(rec.Body.String(), "fixture") {
				t.Fatal(rec.Code, rec.Body.String())
			}
			if again := behaviorCall(RegisterRunner, "mac", `{"target":"example"`+token); again.Code != 409 {
				t.Fatal("duplicate queued", again.Code)
			}
			after, _ := os.ReadFile(ConfigPath)
			if strings.Contains(string(after), "fixture") || retry && string(before) != string(after) {
				t.Fatal("credentials persisted or saved configuration changed")
			}
			done := startRegistrationWorker(registrationQueue)
			close(registrationQueue)
			<-done
			if result := readRegResult(t, dir); !result.Success {
				t.Fatal(result.Message)
			}
			if _, busy := registering.Load(dir); busy {
				t.Fatal("reservation retained")
			}
			for deadline := time.Now().Add(3 * time.Second); ; time.Sleep(10 * time.Millisecond) {
				if _, err := os.Stat(filepath.Join(dir, "started")); err == nil {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("runner did not start")
				}
			}
			if again := behaviorCall(RegisterRunner, "mac", `{"target":"example"`+token); again.Code != 409 {
				t.Fatal("registered runner accepted", again.Code)
			}
		})
	}
}

func TestFinishSetupRejectsInvalidRequests(t *testing.T) {
	cfg := behaviorConfig(t)
	isolateRegistrationQueue(t)
	for _, tc := range []struct {
		body   string
		status int
	}{
		{`{`, 400}, {`{"registration_token":" "}`, 400},
		{`{"target":"other","registration_token":"fixture"}`, 409},
	} {
		if rec := behaviorCall(RegisterRunner, "demo", tc.body); rec.Code != tc.status {
			t.Fatal(rec.Code)
		}
	}
	const valid = `{"target":"owner/repo","registration_token":"fixture"}`
	if err := os.WriteFile(cfg.Runners.BasePath+"/demo", nil, 0600); err != nil {
		t.Fatal(err)
	}
	if rec := behaviorCall(RegisterRunner, "demo", valid); rec.Code != 500 {
		t.Fatal(rec.Code)
	}
	if err := os.WriteFile(ConfigPath, []byte("invalid: ["), 0600); err != nil {
		t.Fatal(err)
	}
	if rec := behaviorCall(RegisterRunner, "demo", valid); rec.Code != 500 {
		t.Fatal(rec.Code)
	}
	if len(registrationQueue) != 0 {
		t.Fatal("invalid request queued")
	}
}

func TestRegistrationResultRedactsToken(t *testing.T) {
	isolateConfigPath(t)
	dir := newRegDir(t, `echo "invalid token $4"; exit 1`)
	j := job(dir)
	runRegistrationJob(j)
	if result := readRegResult(t, dir); result.Success || strings.Contains(result.Message, j.Token) {
		t.Fatal("unredacted result")
	}
}
