// Package local renders the local environment of a repository as a Docker
// Compose project: one service for each unit that declares the local section
// in its deploy config, and one service for each dependency in the ops config.
package local

import (
	"bytes"
	"fmt"
	"net"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	pkgapp "ops/pkg/app"
	"ops/pkg/config"
	"ops/pkg/shellenv"

	"gopkg.in/yaml.v3"
)

// Unit is one app of the repository in the local environment.
type Unit struct {
	// ID is the Compose service name: the name of the app.
	ID string
	// Root is the directory of the app, relative to the repository root.
	Root string
	// Section is the merged config of the local section.
	Section pkgapp.AppSection
	// Secrets lists the variable names of the secrets of the local section.
	Secrets []string
	// Dev holds the dev mode overrides, or nil.
	Dev *pkgapp.DevConfig
	// BuildArgs are the build_args of the global section and the local
	// section: the values that "ops build" gives to the image build.
	BuildArgs map[string]string
}

// Options are the inputs of Render that do not come from a config file.
type Options struct {
	// Project is the Compose project name.
	Project string
	// RepoRoot is the absolute path of the repository root.
	RepoRoot string
	// Dev selects the dev mode: a unit with a dev table gets its bind
	// mounts and its dev command.
	Dev bool
}

// Compose is the generated Compose file.
type Compose struct {
	Name     string             `yaml:"name"`
	Services map[string]Service `yaml:"services"`
	Volumes  map[string]Volume  `yaml:"volumes,omitempty"`
}

// Service is one service of the Compose file.
type Service struct {
	Image       string                `yaml:"image,omitempty"`
	Build       *Build                `yaml:"build,omitempty"`
	Entrypoint  []string              `yaml:"entrypoint,omitempty"`
	Command     []string              `yaml:"command,omitempty"`
	Environment map[string]string     `yaml:"environment,omitempty"`
	Ports       []string              `yaml:"ports,omitempty"`
	Volumes     []string              `yaml:"volumes,omitempty"`
	Healthcheck *Healthcheck          `yaml:"healthcheck,omitempty"`
	DependsOn   map[string]Dependency `yaml:"depends_on,omitempty"`
}

// Build is the build section of a unit service.
type Build struct {
	Context    string            `yaml:"context"`
	Dockerfile string            `yaml:"dockerfile"`
	Args       map[string]string `yaml:"args,omitempty"`
}

// Healthcheck is the health check of a service.
type Healthcheck struct {
	Test        []string `yaml:"test"`
	Interval    string   `yaml:"interval,omitempty"`
	Timeout     string   `yaml:"timeout,omitempty"`
	Retries     int      `yaml:"retries,omitempty"`
	StartPeriod string   `yaml:"start_period,omitempty"`
}

// Dependency is one entry of depends_on.
type Dependency struct {
	Condition string `yaml:"condition"`
}

// Volume is a named volume. It has no options.
type Volume struct{}

// SecretVar connects one secret of a unit to the variable that carries its
// value from ops to Docker Compose.
type SecretVar struct {
	Unit string
	// Name is the variable name in the container.
	Name string
	// Var is the variable name in the environment of Docker Compose.
	Var string
}

// Rendered is the result of Render.
type Rendered struct {
	Compose Compose
	// SecretVars lists the variables that the Compose file reads from the
	// environment, sorted by unit and by name. The file holds a reference to
	// each variable and never a value.
	SecretVars []SecretVar
}

var (
	serviceNameRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]*$`)
	volumeNameRe  = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)
	projectBadRe  = regexp.MustCompile(`[^a-z0-9_-]+`)
	notVarCharRe  = regexp.MustCompile(`[^A-Z0-9]`)
)

// ProjectName returns a valid Compose project name for name: lower case
// letters, digits, "-" and "_", with a letter or a digit first.
func ProjectName(name string) string {
	out := projectBadRe.ReplaceAllString(strings.ToLower(name), "-")
	return strings.TrimLeft(out, "-_")
}

// Render builds the Compose file for the units and the dependencies. It
// returns an error when two services have the same name, when two services
// publish the same host port, when two secrets map to the same variable, or
// when a value cannot go in a Compose file.
func Render(units []Unit, deps map[string]config.LocalDependency, opts Options) (*Rendered, error) {
	if opts.Project == "" {
		return nil, fmt.Errorf("the Compose project name is empty; set local.project or project in the ops config")
	}
	if len(units) == 0 {
		return nil, fmt.Errorf("no unit to render")
	}

	out := &Rendered{Compose: Compose{Name: opts.Project, Services: map[string]Service{}}}
	ports := portOwners{}

	depNames := make([]string, 0, len(deps))
	for name := range deps {
		depNames = append(depNames, name)
	}
	sort.Strings(depNames)

	dependsOn := map[string]Dependency{}
	for _, name := range depNames {
		svc, volumes, err := renderDependency(name, deps[name], opts, ports)
		if err != nil {
			return nil, fmt.Errorf("local.dependencies.%s: %w", name, err)
		}
		out.Compose.Services[name] = svc
		for _, v := range volumes {
			if out.Compose.Volumes == nil {
				out.Compose.Volumes = map[string]Volume{}
			}
			out.Compose.Volumes[v] = Volume{}
		}
		condition := "service_started"
		if svc.Healthcheck != nil {
			condition = "service_healthy"
		}
		dependsOn[name] = Dependency{Condition: condition}
	}

	sorted := slices.Clone(units)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].ID < sorted[j].ID })

	prefixes := map[string]string{}
	varOwners := map[string]SecretVar{}
	for _, unit := range sorted {
		if !serviceNameRe.MatchString(unit.ID) {
			return nil, fmt.Errorf("unit %q: the name is not a valid Compose service name", unit.ID)
		}
		if _, exists := out.Compose.Services[unit.ID]; exists {
			return nil, fmt.Errorf("unit %q: another unit or dependency has the same name", unit.ID)
		}
		prefix := secretVarPrefix(unit.ID)
		if other, exists := prefixes[prefix]; exists {
			return nil, fmt.Errorf("units %q and %q map to the same variable prefix %s; rename one of them", other, unit.ID, prefix)
		}
		prefixes[prefix] = unit.ID

		svc, secretVars, err := renderUnit(unit, prefix, opts, ports)
		if err != nil {
			return nil, fmt.Errorf("unit %q: %w", unit.ID, err)
		}
		if len(dependsOn) > 0 {
			svc.DependsOn = dependsOn
		}
		// The prefixes differ, but two complete names can still be equal:
		// one variable would then carry the secret of two units.
		for _, v := range secretVars {
			if other, exists := varOwners[v.Var]; exists {
				return nil, fmt.Errorf(
					"the secret %s of unit %q and the secret %s of unit %q map to the same variable %s; rename one of them",
					other.Name, other.Unit, v.Name, v.Unit, v.Var,
				)
			}
			varOwners[v.Var] = v
		}
		out.Compose.Services[unit.ID] = svc
		out.SecretVars = append(out.SecretVars, secretVars...)
	}
	return out, nil
}

// YAML returns the Compose file as text.
func (r *Rendered) YAML() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("# Generated by \"ops local\". Do not edit: the next deploy replaces this file.\n")
	buf.WriteString("# The file has no secret value. Each secret is a reference to a variable\n")
	buf.WriteString("# that ops sets in the environment of Docker Compose.\n")
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(r.Compose); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func renderUnit(unit Unit, prefix string, opts Options, ports portOwners) (Service, []SecretVar, error) {
	section := unit.Section
	svc := Service{
		Build: &Build{
			Context:    escape(absPath(opts.RepoRoot, unit.Root)),
			Dockerfile: "Dockerfile",
		},
		Entrypoint: escapeAll(section.EntryPoint),
		Command:    escapeAll(section.Command),
	}
	if len(unit.BuildArgs) > 0 {
		svc.Build.Args = map[string]string{}
		for name, value := range unit.BuildArgs {
			svc.Build.Args[name] = escape(value)
		}
	}

	if len(section.Environment) > 0 || len(unit.Secrets) > 0 {
		svc.Environment = map[string]string{}
	}
	for name, value := range section.Environment {
		svc.Environment[name] = escape(value)
	}

	secrets := slices.Clone(unit.Secrets)
	sort.Strings(secrets)
	secretVars := make([]SecretVar, 0, len(secrets))
	for _, name := range secrets {
		if !shellenv.ValidName(name) {
			return Service{}, nil, fmt.Errorf("the secret %q is not a valid variable name", name)
		}
		v := prefix + name
		// The reference is the one place where "$" stays unescaped.
		svc.Environment[name] = "${" + v + "}"
		secretVars = append(secretVars, SecretVar{Unit: unit.ID, Name: name, Var: v})
	}

	for _, p := range append([]int{section.Port}, section.Ports...) {
		if p == 0 {
			continue
		}
		host := strconv.Itoa(p)
		entry := "127.0.0.1:" + host + ":" + host
		if slices.Contains(svc.Ports, entry) {
			continue
		}
		if err := ports.claim(host, unit.ID); err != nil {
			return Service{}, nil, err
		}
		svc.Ports = append(svc.Ports, entry)
	}

	if hc := section.ContainerHC; len(hc.Command) > 0 {
		svc.Healthcheck = &Healthcheck{
			Test:        escapeAll(hc.Command),
			Interval:    seconds(hc.Interval),
			Timeout:     seconds(hc.Timeout),
			Retries:     hc.Retries,
			StartPeriod: seconds(hc.StartPeriod),
		}
	}

	if opts.Dev && unit.Dev != nil {
		if len(unit.Dev.Command) > 0 {
			svc.Command = escapeAll(unit.Dev.Command)
		}
		for _, mount := range unit.Dev.Mounts {
			parts := strings.Split(mount, ":")
			if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
				return Service{}, nil, fmt.Errorf("the dev mount %q is not \"host:container\"", mount)
			}
			// A relative host path starts at the directory of the unit.
			source := parts[0]
			if !filepath.IsAbs(source) {
				source = filepath.Join(unit.Root, source)
			}
			parts[0] = absPath(opts.RepoRoot, source)
			svc.Volumes = append(svc.Volumes, escape(strings.Join(parts, ":")))
		}
	}

	return svc, secretVars, nil
}

func renderDependency(name string, dep config.LocalDependency, opts Options, ports portOwners) (Service, []string, error) {
	if !serviceNameRe.MatchString(name) {
		return Service{}, nil, fmt.Errorf("the name is not a valid Compose service name")
	}
	if dep.Image == "" {
		return Service{}, nil, fmt.Errorf("image is required")
	}
	svc := Service{
		Image:   escape(dep.Image),
		Command: escapeAll(dep.Command),
	}

	for _, entry := range dep.Environment {
		key, value, ok := strings.Cut(entry, "=")
		if !ok || key == "" {
			return Service{}, nil, fmt.Errorf("the environment entry %q is not \"NAME=value\"", entry)
		}
		if svc.Environment == nil {
			svc.Environment = map[string]string{}
		}
		svc.Environment[key] = escape(value)
	}

	for _, port := range dep.Ports {
		spec, proto, _ := strings.Cut(port, "/")
		parts := strings.Split(spec, ":")
		switch len(parts) {
		case 1:
			// Container port only: Docker selects a free host port. Without
			// an address Docker publishes the port on all the interfaces.
			spec = "127.0.0.1::" + spec
		case 2:
			if err := ports.claimSpec(parts[0], name); err != nil {
				return Service{}, nil, err
			}
			spec = "127.0.0.1:" + spec
		case 3:
			if ip := net.ParseIP(parts[0]); ip == nil || !ip.IsLoopback() {
				return Service{}, nil, fmt.Errorf(
					"the port %q names the address %q; ops publishes a port on a loopback address only, such as 127.0.0.1",
					port, parts[0],
				)
			}
			if err := ports.claimSpec(parts[1], name); err != nil {
				return Service{}, nil, err
			}
		default:
			return Service{}, nil, fmt.Errorf("the port %q is not \"host:container\"", port)
		}
		if proto != "" {
			spec += "/" + proto
		}
		svc.Ports = append(svc.Ports, escape(spec))
	}

	named := []string{}
	for _, volume := range dep.Volumes {
		parts := strings.Split(volume, ":")
		if len(parts) >= 2 {
			if volumeNameRe.MatchString(parts[0]) {
				named = append(named, parts[0])
			} else {
				parts[0] = absPath(opts.RepoRoot, parts[0])
			}
		}
		svc.Volumes = append(svc.Volumes, escape(strings.Join(parts, ":")))
	}

	if len(dep.HealthCheck) > 0 {
		svc.Healthcheck = &Healthcheck{Test: escapeAll(dep.HealthCheck), Interval: "5s", Retries: 12}
	}
	return svc, named, nil
}

// portOwners records which service publishes each host port.
type portOwners map[string]string

func (p portOwners) claim(hostPort, owner string) error {
	if other, taken := p[hostPort]; taken && other != owner {
		return fmt.Errorf(
			"the host port %s is also published by %q; give one of them a different port in the local environment",
			hostPort, other,
		)
	}
	p[hostPort] = owner
	return nil
}

// claimSpec claims the host part of a port entry of a dependency. An empty
// host part claims nothing: Docker selects a free host port. A range such as
// "8000-8002" claims each port of the range, so a port inside the range of
// another service is a conflict.
func (p portOwners) claimSpec(hostPart, owner string) error {
	if hostPart == "" {
		return nil
	}
	first, last, isRange := strings.Cut(hostPart, "-")
	if !isRange {
		return p.claim(hostPart, owner)
	}
	from, errFrom := strconv.Atoi(first)
	to, errTo := strconv.Atoi(last)
	if errFrom != nil || errTo != nil || from < 1 || to > 65535 || from > to {
		return fmt.Errorf("the host port range %q is not valid", hostPart)
	}
	for port := from; port <= to; port++ {
		if err := p.claim(strconv.Itoa(port), owner); err != nil {
			return err
		}
	}
	return nil
}

// secretVarPrefix returns the prefix of the variables that carry the secrets
// of a unit, for example "OPS_SECRET_PUBLIC_API__" for the unit "public-api".
// The two underscores divide the unit from the secret name, so the units
// "api" and "api-db" do not share a variable for the usual names.
func secretVarPrefix(unitID string) string {
	return "OPS_SECRET_" + notVarCharRe.ReplaceAllString(strings.ToUpper(unitID), "_") + "__"
}

// escape makes Compose read value literally: Compose replaces "$$" with "$"
// and expands a single "$".
func escape(value string) string {
	return strings.ReplaceAll(value, "$", "$$")
}

func escapeAll(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = escape(v)
	}
	return out
}

func seconds(n int) string {
	if n <= 0 {
		return ""
	}
	return strconv.Itoa(n) + "s"
}

func absPath(root, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(root, path)
}
