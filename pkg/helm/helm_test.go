package helm

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ops/pkg/config"
)

func TestArgs(t *testing.T) {
	t.Parallel()

	public := config.HelmConfig{
		Repository: "https://example.com/charts", Chart: "grafana", Version: "8.10.1",
		Release: "web", Namespace: "tools", Atomic: true,
	}
	local := config.HelmConfig{Chart: "./chart", Release: "web", Namespace: "tools"}
	source := " --repo https://example.com/charts --version 8.10.1 --values a.yaml --values b.yaml"

	for _, tt := range []struct {
		name    string
		cfg     config.HelmConfig
		command string
		major   int
		want    string
	}{
		{"plan", public, Plan, 4, "diff upgrade web grafana --reset-values --allow-unreleased --three-way-merge --dry-run=server --namespace tools --kube-context ctx" + source},
		{"deploy with helm 4", public, Deploy, 4, "upgrade web grafana --reset-values --install --create-namespace --rollback-on-failure --namespace tools --kube-context ctx" + source},
		{"deploy with helm 3", public, Deploy, 3, "upgrade web grafana --reset-values --install --create-namespace --atomic --namespace tools --kube-context ctx" + source},
		{"render", public, Render, 4, "template web grafana --namespace tools" + source},
		{"local chart", local, Deploy, 4, "upgrade web ./chart --reset-values --install --create-namespace --namespace tools --kube-context ctx --values a.yaml --values b.yaml"},
	} {
		got, err := args(tt.cfg, Options{Command: tt.command, Context: "ctx"}, []string{"a.yaml", "b.yaml"}, tt.major)
		if err != nil || strings.Join(got, " ") != tt.want {
			t.Errorf("%s:\n got %v (%v)\nwant %s", tt.name, got, err, tt.want)
		}
	}

	for _, command := range []string{Plan, Deploy} {
		if got, err := args(local, Options{Command: command}, nil, 4); err == nil {
			t.Errorf("%s without a context = %v, want an error", command, got)
		}
	}
	if _, err := args(local, Options{Command: Render}, nil, 4); err != nil {
		t.Errorf("render needs no context: %v", err)
	}
	if _, err := args(local, Options{Command: "uninstall", Context: "ctx"}, nil, 4); err == nil {
		t.Error("an unknown command must be an error")
	}
}

func TestVersions(t *testing.T) {
	t.Parallel()

	for out, want := range map[string]int{"v4.1.4+g05fa379\n": 4, "WARNING: x\nv3.17.0+g1": 3} {
		if got, err := parseVersion(out); err != nil || got[0] != want {
			t.Errorf("parseVersion(%q) = %v, %v", out, got, err)
		}
	}
	for out, wantErr := range map[string]bool{
		"3.15.1\n": false, "3.15.16": false, "4.0.0": false,
		"3.15.0": true, "3.8.0": true, "dev": true,
	} {
		if err := diffVersionError(out); (err != nil) != wantErr {
			t.Errorf("diffVersionError(%q) = %v, want an error: %v", out, err, wantErr)
		}
	}
}

func TestHideSecretData(t *testing.T) {
	t.Parallel()

	configMap := "---\n# Source: a.yaml\nkind: ConfigMap\ndata:\n  text: |\n    kind: Secret\n    a: b\n"
	in := configMap + `---
apiVersion: v1
kind: Secret
metadata:
  name: web
data:
  one: czNjcmV0
stringData:
  two: s3cret
---
kind: List
items:
  - kind: Secret
    data: {three: czNjcmV0}
---
kind: Secret
data: "czNjcmV0"
---
kind: Secret
<<: {stringData: {four: s3cret}}
---
kind: SecretList
items:
  - stringData: {five: s3cret}
`
	out, err := hideSecretData([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	if !strings.HasPrefix(got, configMap) {
		t.Errorf("the ConfigMap changed:\n%s", got)
	}
	if strings.Contains(got, "s3cret") || strings.Contains(got, "czNjcmV0") {
		t.Errorf("a secret value is in the output:\n%s", got)
	}
	if strings.Count(got, hiddenValue) != 6 || !strings.Contains(got, "name: web") {
		t.Errorf("want 6 hidden values and the metadata:\n%s", got)
	}

	if out, err := hideSecretData([]byte("kind: Secret\ndata: {a: s3cret\n")); err == nil || strings.Contains(err.Error(), "s3cret") {
		t.Errorf("invalid YAML = %q, %v; want an error without the value", out, err)
	}
}

func TestCheckFormat(t *testing.T) {
	t.Parallel()

	sops := []byte("password: ENC[x]\nsops:\n  mac: ENC[y]\n")
	other := []byte("password: 1000abcd\n")
	for _, tt := range []struct {
		format  string
		content []byte
		wantErr bool
	}{
		{"sops", sops, false},
		{"werf", other, false},
		{"sops", other, true},
		{"werf", sops, true},
		{"sops", []byte("sops: text\n"), true},
	} {
		if err := checkFormat(tt.format, "f.yaml", tt.content); (err != nil) != tt.wantErr {
			t.Errorf("%s %q: error = %v, want an error: %v", tt.format, tt.content, err, tt.wantErr)
		}
	}
}

// fakeTool puts a shell script in PATH in place of a tool.
func fakeTool(t *testing.T, name, script string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestDecryptToTemp(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	t.Chdir(t.TempDir())
	if err := os.WriteFile("stage.yaml", []byte("sops: {mac: x}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	fakeTool(t, "sops", `echo "password: plain"`)

	cfg := config.HelmConfig{SecretsFormat: "sops", SecretsFiles: []string{"stage.yaml"}}
	files, _, remove, err := decryptToTemp(context.Background(), cfg)
	if err != nil || len(files) != 1 {
		t.Fatalf("decryptToTemp = %v, %v", files, err)
	}
	info, err := os.Stat(files[0])
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, want 0600", info.Mode().Perm())
	}
	if content, _ := os.ReadFile(files[0]); string(content) != "password: plain\n" {
		t.Errorf("content = %q", content)
	}
	if err := remove(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Dir(files[0])); !os.IsNotExist(err) {
		t.Errorf("the temporary directory stays: %v", err)
	}
}

// A failed deployment must also remove the decrypted files.
func TestRunRemovesSecretsAfterAnError(t *testing.T) {
	temp := t.TempDir()
	t.Setenv("TMPDIR", temp)
	t.Chdir(t.TempDir())
	if err := os.WriteFile("stage.yaml", []byte("sops: {mac: x}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	fakeTool(t, "sops", `echo "password: plain"`)
	fakeTool(t, "helm", `[ "$1" = version ] && echo v4.1.4 && exit 0; exit 1`)

	cfg := config.HelmConfig{
		Chart: "./chart", Release: "web", Namespace: "tools", SecretsFormat: "sops", SecretsFiles: []string{"stage.yaml"},
	}
	if err := Run(cfg, Options{Command: Deploy, Context: "ctx"}); err == nil {
		t.Error("want the error of helm")
	}
	entries, err := os.ReadDir(temp)
	if err != nil || len(entries) != 0 {
		t.Errorf("files stay in the temporary directory: %v, %v", entries, err)
	}
}

func TestRunStopsOnAMissingFile(t *testing.T) {
	t.Chdir(t.TempDir())
	cfg := config.HelmConfig{
		Chart: "./chart", Release: "web", Namespace: "tools", SecretsFormat: "werf", ValuesFiles: []string{"values/typo.yaml"},
	}
	if err := Run(cfg, Options{Command: Render}); err == nil || !strings.Contains(err.Error(), "values/typo.yaml") {
		t.Errorf("error = %v, want one that names the file", err)
	}
}

// Helm accepts a duplicate key. Only a Secret must be decoded to be hidden.
func TestHideSecretDataWithADuplicateKey(t *testing.T) {
	t.Parallel()

	in := "kind: ConfigMap\ndata: {a: b}\ndata: {a: c}\n"
	if out, err := hideSecretData([]byte(in)); err != nil || string(out) != in {
		t.Errorf("ConfigMap = %q, %v; want no change", out, err)
	}
	in = "kind: Secret\ndata: {a: s3cret}\ndata: {a: s3cret}\n"
	if out, err := hideSecretData([]byte(in)); err == nil {
		t.Errorf("Secret = %q; want an error", out)
	}
}

func TestRedactWriter(t *testing.T) {
	t.Parallel()

	secrets, err := secretStrings([]byte("a: {b: ['tok\"en-{{', true]}\nkey: |\n  first-line\n  second-line\nport: 443\nshort: 'x{{'\nempty: ''\n"))
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	w := &redactWriter{w: &out, secrets: secrets}
	for _, part := range []string{
		"port 443 is true\n",
		`cannot parse template "tok\"e`, `n-{{": unclosed action` + "\n",
		"raw tok\"en-{{\n",
		"base64 dG9rImVuLXt7\n",
		"one line second-line\n",
		`cannot parse template "x{{": unclosed action` + "\n",
		`an empty "" value` + "\n",
		"last",
	} {
		if n, err := w.Write([]byte(part)); err != nil || n != len(part) {
			t.Fatalf("Write = %d, %v", n, err)
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	want := "port 443 is true\n" + strings.Repeat(hiddenLine, 5) + "an empty \"\" value\nlast"
	if out.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", out.String(), want)
	}

	if _, err := secretStrings([]byte("a: {s3cret\n")); err == nil || strings.Contains(err.Error(), "s3cret") {
		t.Errorf("error = %v, want one without the value", err)
	}
}

// A stop signal must also stop a decryption that waits for a key service.
func TestDecryptStopsWithTheContext(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	t.Chdir(t.TempDir())
	if err := os.WriteFile("stage.yaml", []byte("sops: {mac: x}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	fakeTool(t, "sops", "exec sleep 30")

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, _, remove, err := decryptToTemp(ctx, config.HelmConfig{SecretsFormat: "sops", SecretsFiles: []string{"stage.yaml"}})
	if err == nil || time.Since(start) > 10*time.Second {
		t.Errorf("decryptToTemp = %v after %v, want a fast error", err, time.Since(start))
	}
	if err := remove(); err != nil {
		t.Error(err)
	}
}
