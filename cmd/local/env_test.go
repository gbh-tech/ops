package local

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	pkgapp "ops/pkg/app"
	pkglocal "ops/pkg/local"
)

func TestSplitEnvArgs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		args        []string
		dashAt      int
		wantUnit    string
		wantCommand []string
		wantErr     string
	}{
		{name: "no argument", args: nil, dashAt: -1},
		{name: "unit", args: []string{"api"}, dashAt: -1, wantUnit: "api"},
		{
			name: "unit and command", args: []string{"api", "npm", "run", "dev"}, dashAt: 1,
			wantUnit: "api", wantCommand: []string{"npm", "run", "dev"},
		},
		{
			name: "command without a unit", args: []string{"sh", "-c", "echo $A"}, dashAt: 0,
			wantCommand: []string{"sh", "-c", "echo $A"},
		},
		{name: "command without the dash", args: []string{"api", "npm"}, dashAt: -1, wantErr: `after "--"`},
		{name: "two units before the dash", args: []string{"api", "worker", "npm"}, dashAt: 2, wantErr: "takes one unit"},
		{name: "dash without a command", args: []string{"api"}, dashAt: 1, wantErr: "no command"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			unit, command, err := splitEnvArgs(tt.args, tt.dashAt)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want it to contain %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("splitEnvArgs returned an error: %v", err)
			}
			if unit != tt.wantUnit || !reflect.DeepEqual(command, tt.wantCommand) {
				t.Errorf("splitEnvArgs = %q, %v; want %q, %v", unit, command, tt.wantUnit, tt.wantCommand)
			}
		})
	}
}

func TestSelectUnits(t *testing.T) {
	t.Parallel()

	api := pkglocal.DiscoveredUnit{Unit: pkglocal.Unit{ID: "public-api", Root: "apps/public_api"}}
	worker := pkglocal.DiscoveredUnit{Unit: pkglocal.Unit{ID: "worker", Root: "apps/worker"}}
	units := []pkglocal.DiscoveredUnit{api, worker}

	tests := []struct {
		name     string
		units    []pkglocal.DiscoveredUnit
		unit     string
		monoRepo bool
		want     []string
		wantFull bool
		wantErr  string
	}{
		{name: "the ID of a unit", units: units, unit: "public-api", monoRepo: true, want: []string{"public-api"}, wantFull: true},
		{name: "the directory of a unit", units: units, unit: "public_api", monoRepo: true, want: []string{"public-api"}, wantFull: true},
		{name: "no name in a mono-repo", units: units, monoRepo: true, want: []string{"public-api", "worker"}},
		{name: "no name in a single repo", units: []pkglocal.DiscoveredUnit{api}, want: []string{"public-api"}, wantFull: true},
		{name: "unknown unit", units: units, unit: "billing", monoRepo: true, wantErr: `unknown unit "billing"; the units of the local environment are: public-api, worker`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			selected, full, err := selectUnits(tt.units, tt.unit, tt.monoRepo)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("selectUnits returned an error: %v", err)
			}
			got := []string{}
			for _, unit := range selected {
				got = append(got, unit.ID)
			}
			if !reflect.DeepEqual(got, tt.want) || full != tt.wantFull {
				t.Errorf("selectUnits = %v, full %v; want %v, full %v", got, full, tt.want, tt.wantFull)
			}
		})
	}
}

func TestMergeSecretSpecs(t *testing.T) {
	t.Parallel()

	shared := pkgapp.EnvSecretSpec{Name: "API_TOKEN", SecretID: "team/local", JSONKey: "API_TOKEN"}
	database := pkgapp.EnvSecretSpec{Name: "DATABASE_URL", SecretID: "team/local", JSONKey: "DATABASE_URL"}
	other := pkgapp.EnvSecretSpec{Name: "API_TOKEN", SecretID: "worker/local", JSONKey: "API_TOKEN"}

	byUnit := map[string][]pkgapp.EnvSecretSpec{
		"api":     {shared, database},
		"worker":  {shared},
		"billing": {other},
	}
	resolved := []string{}
	resolve := func(_ pkgapp.AppConfig, _ string, serviceName string) ([]pkgapp.EnvSecretSpec, error) {
		resolved = append(resolved, serviceName)
		if serviceName == "broken" {
			return nil, errors.New("bad secrets")
		}
		return byUnit[serviceName], nil
	}
	unit := func(id string, secrets ...string) pkglocal.DiscoveredUnit {
		return pkglocal.DiscoveredUnit{Unit: pkglocal.Unit{ID: id, Secrets: secrets}, SecretsName: id}
	}

	// Two units that read one variable from the same key share one spec. A
	// unit without secrets is not resolved: the resolver stops on a section
	// that declares none.
	got, err := mergeSecretSpecs([]pkglocal.DiscoveredUnit{
		unit("api", "API_TOKEN", "DATABASE_URL"), unit("static"), unit("worker", "API_TOKEN"),
	}, "local", resolve)
	if err != nil {
		t.Fatalf("mergeSecretSpecs returned an error: %v", err)
	}
	if want := []pkgapp.EnvSecretSpec{shared, database}; !reflect.DeepEqual(got, want) {
		t.Errorf("mergeSecretSpecs = %+v, want %+v", got, want)
	}
	if want := []string{"api", "worker"}; !reflect.DeepEqual(resolved, want) {
		t.Errorf("resolved units = %v, want %v", resolved, want)
	}

	_, err = mergeSecretSpecs([]pkglocal.DiscoveredUnit{
		unit("api", "API_TOKEN", "DATABASE_URL"), unit("billing", "API_TOKEN"),
	}, "local", resolve)
	if err == nil || !strings.Contains(err.Error(), `"api" and "billing" read API_TOKEN from different secrets`) {
		t.Errorf("error = %v, want one that names the two units and the variable", err)
	}

	_, err = mergeSecretSpecs([]pkglocal.DiscoveredUnit{unit("broken", "A")}, "local", resolve)
	if err == nil || !strings.Contains(err.Error(), `unit "broken": bad secrets`) {
		t.Errorf("error = %v, want the error of the resolver with the unit", err)
	}
}

func TestCommandEnviron(t *testing.T) {
	t.Parallel()

	base := []string{"PATH=/usr/bin", "LOG_LEVEL=info", "EMPTY=", "LOG_LEVEL=warn", "URL=a=b"}
	values := map[string]string{"LOG_LEVEL": "debug", "API_TOKEN": "x=y", "BLANK": ""}

	got := commandEnviron(base, values)
	want := []string{"PATH=/usr/bin", "EMPTY=", "URL=a=b", "API_TOKEN=x=y", "BLANK=", "LOG_LEVEL=debug"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("commandEnviron = %v, want %v (one entry for each name)", got, want)
	}

	if got := commandEnviron(base, nil); !reflect.DeepEqual(got, base) {
		t.Errorf("commandEnviron without values = %v, want the base %v", got, base)
	}
}

func TestOverlayDeclared(t *testing.T) {
	t.Parallel()

	values := map[string]string{"API_TOKEN": "team", "DATABASE_URL": "team-db", "OTHER": "o"}
	personal := map[string]string{"DATABASE_URL": "mine-db", "API_TOKEN": "mine", "NOT_DECLARED": "x"}

	names := overlayDeclared(values, personal)
	if want := []string{"API_TOKEN", "DATABASE_URL"}; !reflect.DeepEqual(names, want) {
		t.Errorf("replaced names = %v, want %v", names, want)
	}
	want := map[string]string{"API_TOKEN": "mine", "DATABASE_URL": "mine-db", "OTHER": "o"}
	if !reflect.DeepEqual(values, want) {
		t.Errorf("values = %v, want %v (a key that the unit does not declare is not added)", values, want)
	}

	if names := overlayDeclared(values, nil); len(names) != 0 {
		t.Errorf("replaced names without a personal secret = %v, want none", names)
	}
}

func TestResolveCommand(t *testing.T) {
	t.Parallel()

	bin := t.TempDir()
	tool := filepath.Join(bin, "project-tool")
	if err := os.WriteFile(tool, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	// A file that is not executable is not a command.
	if err := os.WriteFile(filepath.Join(bin, "notes"), []byte("text\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	empty := t.TempDir()
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh in PATH")
	}
	list := func(dirs ...string) string {
		return "PATH=" + strings.Join(dirs, string(filepath.ListSeparator))
	}

	tests := []struct {
		name    string
		command string
		environ []string
		want    string
		wantErr bool
	}{
		{
			name:    "a command that only the PATH of the values has",
			command: "project-tool",
			environ: []string{"HOME=/home/dev", list(empty, bin)},
			want:    tool,
		},
		{
			name:    "the PATH of the values replaces the PATH of ops",
			command: "sh",
			environ: []string{list(empty)},
			wantErr: true,
		},
		{
			name:    "no PATH in the values",
			command: "sh",
			environ: []string{"HOME=/home/dev"},
			want:    sh,
		},
		{
			name:    "a path needs no search",
			command: tool,
			environ: []string{list(empty)},
			want:    tool,
		},
		{
			name:    "a file that is not executable",
			command: "notes",
			environ: []string{list(bin)},
			wantErr: true,
		},
		{
			name:    "an entry that is not an absolute path",
			command: "project-tool",
			environ: []string{list("", ".", "bin")},
			wantErr: true,
		},
		{
			name:    "the last PATH entry of the environment",
			command: "project-tool",
			environ: []string{list(empty), list(bin)},
			want:    tool,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := resolveCommand(tt.command, tt.environ)
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Errorf("resolveCommand(%q) = %q, %v; want %q, error %v", tt.command, got, err, tt.want, tt.wantErr)
			}
			if tt.wantErr && !errors.Is(err, exec.ErrNotFound) {
				t.Errorf("resolveCommand(%q) error = %v; want exec.ErrNotFound", tt.command, err)
			}
		})
	}
}
