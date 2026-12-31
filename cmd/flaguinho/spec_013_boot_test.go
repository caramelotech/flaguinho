package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func TestSpec013Boot(t *testing.T) {
	t.Run("013-30 empty secret maps start", func(t *testing.T) {
		addr, stop := startSpec013(t, t.TempDir(), map[string]string{
			"PROJECT_SDK_SECRETS":   "{}",
			"PROJECT_WRITE_SECRETS": "{}",
		})
		defer stop()
		assertSpec013Ping(t, addr)
	})
	t.Run("013-31 missing PROJECT_SDK_SECRETS exits", func(t *testing.T) {
		assertSpec013Exit(t, map[string]string{"PROJECT_WRITE_SECRETS": "{}"}, "PROJECT_SDK_SECRETS")
	})
	t.Run("013-32 invalid JSON exits", func(t *testing.T) {
		assertSpec013Exit(t, map[string]string{
			"PROJECT_SDK_SECRETS":   "checkout:sdk-checkout",
			"PROJECT_WRITE_SECRETS": "{}",
		}, "PROJECT_SDK_SECRETS")
	})
}

func TestSpec013MigrationBoot(t *testing.T) {
	dir := t.TempDir()
	writeSpec013Users(t, dir, map[string]any{
		"admin@example.com":  legacyUser("11111111-1111-1111-1111-111111111111", "admin@example.com", "admin", nil),
		"member@example.com": legacyUser("22222222-2222-2222-2222-222222222222", "member@example.com", "member", []string{"checkout"}),
	})

	addr, stop := startSpec013(t, dir, map[string]string{
		"PROJECT_SDK_SECRETS":   "{}",
		"PROJECT_WRITE_SECRETS": "{}",
	})
	defer stop()
	assertSpec013Ping(t, addr)

	stored := readSpec013Users(t, dir)
	admin := stored["admin@example.com"]
	member := stored["member@example.com"]
	if admin["owner"] != true || !emptyGrants(admin["grants"]) || admin["role"] != nil || admin["projects"] != nil {
		t.Fatalf("013-33 admin = %#v", admin)
	}
	if member["owner"] != false || !hasGrant(member["grants"], "checkout", "writer") || member["role"] != nil || member["projects"] != nil {
		t.Fatalf("013-33 member = %#v", member)
	}

	body := spec013Me(t, addr, "admin@example.com", "temporary")
	if !strings.Contains(body, `"owner":true`) {
		t.Fatalf("013-35 GET /me = %s", body)
	}
}

func TestSpec013SeedCommand(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	dry := exec.Command("make", "-C", root, "-n", "seed")
	if out, err := dry.CombinedOutput(); err != nil {
		t.Fatalf("013-34 make seed is missing: %v\n%s", err, out)
	}

	dir := t.TempDir()
	writeSpec013Users(t, dir, map[string]any{
		"bia@example.com": map[string]any{
			"id":                   "33333333-3333-3333-3333-333333333333",
			"email":                "bia@example.com",
			"password_hash":        mustHash(t, "temporary"),
			"owner":                false,
			"grants":               []map[string]string{{"project": "checkout", "role": "writer"}},
			"must_change_password": false,
		},
	})

	bin := filepath.Join(t.TempDir(), "flaguinho-seed")
	build := exec.Command("go", "build", "-o", bin, "./cmd/flaguinho-seed")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("013-34 build seed: %v\n%s", err, out)
	}
	for range 2 {
		run := exec.Command(bin)
		run.Dir = dir
		run.Env = spec013Env("0", map[string]string{
			"PROJECT_SDK_SECRETS":   "{}",
			"PROJECT_WRITE_SECRETS": "{}",
		})
		if out, err := run.CombinedOutput(); err != nil {
			t.Fatalf("013-34 seed: %v\n%s", err, out)
		}
	}

	bia := readSpec013Users(t, dir)["bia@example.com"]
	if bia["owner"] != false || !hasGrant(bia["grants"], "checkout", "writer") {
		t.Fatalf("013-34 bia = %#v", bia)
	}
}

func startSpec013(t *testing.T, dir string, extra map[string]string) (string, func()) {
	t.Helper()
	addr := freeAddress(t)
	_, port, _ := strings.Cut(addr, ":")
	cmd := spec013BootCommand(t, dir, port, extra)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	return addr, func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}
}

func assertSpec013Ping(t *testing.T, addr string) {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	var status int
	var body string
	for time.Now().Before(deadline) {
		resp, err := http.Get("http://" + addr + "/ping")
		if err == nil {
			status = resp.StatusCode
			raw, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			body = strings.TrimSpace(string(raw))
			if status == http.StatusOK {
				return
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("ping %s = (%d, %q), want 200", addr, status, body)
}

func assertSpec013Exit(t *testing.T, extra map[string]string, want string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	cmd := spec013BootCommand(t, t.TempDir(), "0", extra)
	cmd = exec.CommandContext(ctx, cmd.Path, cmd.Args[1:]...)
	cmd.Dir = t.TempDir()
	cmd.Env = spec013Env("0", extra)
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("boot kept running, want exit; output=%s", out)
	}
	if err == nil {
		t.Fatalf("boot succeeded, want exit; output=%s", out)
	}
	if !strings.Contains(string(out), want) {
		t.Fatalf("boot output = %s, want %q", out, want)
	}
}

func spec013BootCommand(t *testing.T, dir, port string, extra map[string]string) *exec.Cmd {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestSpec004BootHelper$")
	cmd.Dir = dir
	cmd.Env = spec013Env(port, extra)
	return cmd
}

func spec013Env(port string, extra map[string]string) []string {
	env := []string{
		"FLAGUINHO_SPEC004_BOOT=1",
		"SECRET_KEY=secret",
		"PORT=" + port,
		"REPOSITORY_TYPE=jsonfile",
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + os.Getenv("HOME"),
	}
	for key, value := range extra {
		env = append(env, key+"="+value)
	}
	return env
}

func writeSpec013Users(t *testing.T, dir string, users map[string]any) {
	t.Helper()
	if err := os.Mkdir(filepath.Join(dir, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(users)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "data", "users.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

func readSpec013Users(t *testing.T, dir string) map[string]map[string]any {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "data", "users.json"))
	if err != nil {
		t.Fatal(err)
	}
	var stored map[string]map[string]any
	if err := json.Unmarshal(raw, &stored); err != nil {
		t.Fatalf("users.json = %s: %v", raw, err)
	}
	return stored
}

func legacyUser(id, email, role string, projects []string) map[string]any {
	user := map[string]any{
		"id":                   id,
		"email":                email,
		"password_hash":        mustHash(nil, "temporary"),
		"role":                 role,
		"must_change_password": false,
	}
	if projects != nil {
		user["projects"] = projects
	}
	return user
}

func mustHash(t *testing.T, password string) string {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		if t != nil {
			t.Fatal(err)
		}
		panic(err)
	}
	return string(hash)
}

func emptyGrants(value any) bool {
	if value == nil {
		return true
	}
	grants, ok := value.([]any)
	return ok && len(grants) == 0
}

func hasGrant(value any, project, role string) bool {
	grants, ok := value.([]any)
	if !ok {
		return false
	}
	for _, item := range grants {
		grant, ok := item.(map[string]any)
		if ok && grant["project"] == project && grant["role"] == role {
			return true
		}
	}
	return false
}

func spec013Me(t *testing.T, addr, email, password string) string {
	t.Helper()
	login, err := http.Post("http://"+addr+"/auth/login", "application/json", strings.NewReader(`{"email":"`+email+`","password":"`+password+`"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer login.Body.Close()
	var cookie *http.Cookie
	for _, item := range login.Cookies() {
		if item.Name == "ff_session" {
			cookie = item
		}
	}
	if cookie == nil {
		body, _ := io.ReadAll(login.Body)
		t.Fatalf("login %s = %d %s", email, login.StatusCode, body)
	}
	req, err := http.NewRequest(http.MethodGet, "http://"+addr+"/me", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.AddCookie(cookie)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /me = %d %s", resp.StatusCode, body)
	}
	return string(body)
}
