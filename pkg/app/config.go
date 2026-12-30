// Package app provides provider-agnostic app config types and file loading.
// It is shared by all providers (ECS, future providers) and by build/push
// commands that need to read app config without depending on any specific
// deployment provider.
package app

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
	"gopkg.in/yaml.v3"
)

// HealthCheckConfig mirrors the container_health_check section.
type HealthCheckConfig struct {
	Interval    int `toml:"interval"     yaml:"interval"`
	Timeout     int `toml:"timeout"      yaml:"timeout"`
	Retries     int `toml:"retries"      yaml:"retries"`
	StartPeriod int `toml:"start_period" yaml:"start_period"`

	// Command is the ECS health check command. The first element must be
	// "CMD" (exec form, no shell) or "CMD-SHELL" (runs via /bin/sh -c).
	// Example: ["CMD-SHELL", "wget -q -O /dev/null http://localhost:8080/health || exit 1"]
	// When empty, ops generates a curl-based CMD-SHELL check using health_check_path and port.
	Command []string `toml:"command" yaml:"command"`
}

// VolumeEFSConfig holds EFS-specific volume settings.
// EFS supports concurrent access from many tasks across availability zones,
// making it safe to define in the [global] app config section.
type VolumeEFSConfig struct {
	FileSystemId      string `toml:"file_system_id"    yaml:"file_system_id"`
	RootDirectory     string `toml:"root_directory"    yaml:"root_directory"`
	TransitEncryption string `toml:"transit_encryption" yaml:"transit_encryption"`
	AccessPointId     string `toml:"access_point_id"   yaml:"access_point_id"`
	// IAM controls whether to use the ECS task role for EFS authorization.
	// Valid values: "ENABLED", "DISABLED". Requires transit_encryption ENABLED.
	IAM string `toml:"iam" yaml:"iam"`
}

// VolumeHostConfig holds bind-mount settings. The volume is scoped to the
// EC2 host, so it is only safe in per-environment sections (not global).
type VolumeHostConfig struct {
	// SourcePath is the absolute path on the host. If empty, Docker assigns
	// an ephemeral directory that is not persisted after the task stops.
	SourcePath string `toml:"source_path" yaml:"source_path"`
}

// VolumeDockerConfig holds Docker-managed volume settings. Like host volumes,
// Docker volumes are host-scoped and must not be used in the global section.
type VolumeDockerConfig struct {
	Driver        string            `toml:"driver"        yaml:"driver"`
	Scope         string            `toml:"scope"         yaml:"scope"`
	Autoprovision *bool             `toml:"autoprovision" yaml:"autoprovision"`
	DriverOpts    map[string]string `toml:"driver_opts"   yaml:"driver_opts"`
	Labels        map[string]string `toml:"labels"        yaml:"labels"`
}

// VolumeConfig defines a single named volume: the task-level storage
// configuration and the container-level mount point in one place.
//
// Exactly one of EFS, Host, or Docker must be set.
//
// Multi-write safety: only EFS may appear in the [global] app config section.
// Host and Docker volumes are host-scoped and must be declared in
// per-environment sections only.
type VolumeConfig struct {
	// Name identifies the volume and must be unique within the task definition.
	Name string `toml:"name" yaml:"name"`
	// ContainerPath is the absolute path inside the container where the volume
	// is mounted.
	ContainerPath string `toml:"container_path" yaml:"container_path"`
	ReadOnly      bool   `toml:"read_only"      yaml:"read_only"`

	EFS    *VolumeEFSConfig    `toml:"efs"    yaml:"efs"`
	Host   *VolumeHostConfig   `toml:"host"   yaml:"host"`
	Docker *VolumeDockerConfig `toml:"docker" yaml:"docker"`
}

// ScheduledTaskConfig describes one recurring task that runs on a cron or
// rate schedule via EventBridge Scheduler. The task reuses the same image and
// IAM roles as the main service but overrides the container command.
type ScheduledTaskConfig struct {
	// Name uniquely identifies this schedule within the app/env pair.
	// Used as the suffix of the EventBridge Scheduler schedule name:
	// "{app}-{env}-{name}".
	Name string `toml:"name" yaml:"name"`

	// Schedule is an EventBridge Scheduler expression:
	//   cron(0 3 * * ? *)   — daily at 03:00 UTC
	//   rate(6 hours)        — every 6 hours
	Schedule string `toml:"schedule" yaml:"schedule"`

	// Command overrides the container entrypoint for this scheduled run.
	Command []string `toml:"command" yaml:"command"`

	// Timezone is the IANA timezone for cron expressions (default: "UTC").
	// Has no effect on rate() expressions.
	Timezone string `toml:"timezone" yaml:"timezone"`

	// Enabled controls whether the schedule is ENABLED or DISABLED in
	// EventBridge Scheduler (default: true).
	Enabled *bool `toml:"enabled" yaml:"enabled"`

	// CPU overrides the task-level CPU units for this scheduled run only.
	// When 0, the task definition's CPU value is used.
	CPU int `toml:"cpu" yaml:"cpu"`

	// Memory overrides the task-level memory in MiB for this scheduled run only.
	// When 0, the task definition's memory value is used.
	Memory int `toml:"memory" yaml:"memory"`

	// CapacityProvider overrides the default ECS capacity provider for this
	// scheduled task only. Supports {service} and {env} placeholders. When
	// empty, ecs.capacity_provider from .ops/config.yaml is used.
	CapacityProvider string `toml:"capacity_provider" yaml:"capacity_provider"`

	// FlexibleWindowMinutes sets the maximum number of minutes EventBridge
	// Scheduler may shift the start time within. 0 = OFF (exact start time).
	FlexibleWindowMinutes int `toml:"flexible_window_minutes" yaml:"flexible_window_minutes"`

	// Description is an optional human-readable note stored on the schedule.
	Description string `toml:"description" yaml:"description"`
}

// AppSection is a single named section within an app config (global, stage,
// production, etc.). Secrets can be a list of strings or a map of
// env-var → json-key; both forms normalise to a map via NormalizeSecrets.
type AppSection struct {
	Name              string `toml:"name"               yaml:"name"`
	AppendEnvironment *bool  `toml:"append_environment" yaml:"append_environment"`
	Image             string `toml:"image"              yaml:"image"`
	Kind              string `toml:"kind"               yaml:"kind"`
	Port              int    `toml:"port"               yaml:"port"`
	Ports             []int  `toml:"ports"              yaml:"ports"`
	CPU               int    `toml:"cpu"                yaml:"cpu"`
	Memory            int    `toml:"memory"             yaml:"memory"`
	Replicas          *int   `toml:"replicas"           yaml:"replicas"`
	// Deprecated: use Replicas instead. Kept for backward compatibility.
	DesiredCount       *int              `toml:"desired_count"       yaml:"desired_count"`
	NetworkMode        string            `toml:"network_mode"        yaml:"network_mode"`
	LaunchType         string            `toml:"launch_type"         yaml:"launch_type"`
	LogDriver          string            `toml:"log_driver"          yaml:"log_driver"`
	HealthCheckPath    string            `toml:"health_check_path"   yaml:"health_check_path"`
	ContainerHC        HealthCheckConfig `toml:"container_health_check" yaml:"container_health_check"`
	DatabaseMigrations bool              `toml:"database_migrations" yaml:"database_migrations"`
	MigrationCommand   []string          `toml:"migration_command"   yaml:"migration_command"`
	SecretsName        string            `toml:"secrets_name"        yaml:"secrets_name"`
	ExecutionRole      string            `toml:"execution_role"      yaml:"execution_role"`
	TaskRole           string            `toml:"task_role"           yaml:"task_role"`
	EntryPoint         []string          `toml:"entrypoint"          yaml:"entrypoint"`
	Command            []string          `toml:"command"             yaml:"command"`
	// GPU reserves GPUs via ECS resourceRequirements (EC2 GPU only).
	// Pointer so gpu = 0 can override a non-zero global value.
	GPU         *int              `toml:"gpu"         yaml:"gpu"`
	Environment map[string]string `toml:"environment" yaml:"environment"`

	// Secrets is intentionally interface{} to handle both list and map forms.
	// Use NormalizeSecrets() to get a canonical map[string]string.
	Secrets interface{} `toml:"secrets" yaml:"secrets"`

	// BuildSecrets lists secrets to fetch from Secrets Manager at image build
	// time. Same list/map forms as Secrets. Fetched values are exposed to the
	// Dockerfile via Docker BuildKit --mount=type=secret.
	BuildSecrets any `toml:"build_secrets" yaml:"build_secrets"`

	// BuildArgs are plain key/value pairs passed as docker --build-arg at
	// build time. Env section values override matching global values; non-
	// matching global values are still included.
	BuildArgs map[string]string `toml:"build_args" yaml:"build_args"`

	// Volumes declares ECS volumes and their container mount points.
	// Per-environment sections may use any volume type. The [global] section
	// is restricted to multi-write-safe types (EFS).
	Volumes []VolumeConfig `toml:"volumes" yaml:"volumes"`

	// ScheduledTasks is the list of recurring tasks that run on a cron or rate
	// schedule via EventBridge Scheduler. Per-environment sections REPLACE the
	// global list entirely (like Volumes), so re-declare all tasks when
	// overriding per-env.
	ScheduledTasks []ScheduledTaskConfig `toml:"scheduled_tasks" yaml:"scheduled_tasks"`
	Subgraph       *SubgraphConfig       `toml:"subgraph"        yaml:"subgraph"`

	// Deployment replaces the deployment of the ops config for this app. Only
	// the [global] section accepts it.
	Deployment string `toml:"deployment" yaml:"deployment"`
	// Helm and Werf have the keys of the helm and werf blocks of the ops
	// config. config.OpsConfig.ForApp decodes them and rejects an unknown key.
	Helm map[string]any `toml:"helm" yaml:"helm"`
	Werf map[string]any `toml:"werf" yaml:"werf"`

	// Dev holds the overrides of the dev mode of "ops local deploy --dev".
	// Only the section of the local environment reads it; a deploy does not.
	Dev *DevConfig `toml:"dev" yaml:"dev"`
}

// DevConfig is the [<env>.dev] table of a local environment section.
type DevConfig struct {
	// Command replaces the container command in dev mode, for example a
	// watcher that reloads the app when a file changes.
	Command []string `toml:"command" yaml:"command"`
	// Mounts lists bind mounts as "host:container" or "host:container:ro".
	// A relative host path starts at the directory of the app.
	Mounts []string `toml:"mounts" yaml:"mounts"`
}

// SubgraphConfig identifies an Apollo subgraph and its SDL relative to the app root.
type SubgraphConfig struct {
	Name   string `toml:"name"   yaml:"name"`
	Schema string `toml:"schema" yaml:"schema"`
}

// AppConfig is the top-level structure of an app's config.toml / config.yaml.
// Keys are section names: "global", "stage", "production", etc.
type AppConfig map[string]AppSection

// LoadFile reads path and unmarshals it into out. The file extension
// determines the parser: .toml uses BurntSushi/toml, .yaml/.yml uses
// gopkg.in/yaml.v3. Any other extension returns an error.
func LoadFile[T any](path string, out *T) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading %q: %w", path, err)
	}

	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".toml":
		md, err := toml.Decode(string(data), out)
		if err != nil {
			return fmt.Errorf("parsing TOML %q: %w", path, err)
		}
		if extras := unknownTOMLKeys(md); len(extras) > 0 {
			return fmt.Errorf(
				"unknown keys in %q: %q\n"+
					"hint: in TOML, every bare key/value after a [subtable] header "+
					"belongs to that subtable, not the parent — move scalars above "+
					"subtable headers or use the [section.key] map form",
				path, strings.Join(extras, ", "),
			)
		}
	case ".yaml", ".yml":
		dec := yaml.NewDecoder(bytes.NewReader(data))
		dec.KnownFields(true)
		if err := dec.Decode(out); err != nil {
			return fmt.Errorf("parsing YAML %q: %w", path, err)
		}
	default:
		return fmt.Errorf("unsupported config format %q (use .toml or .yaml)", ext)
	}
	return nil
}

// unknownTOMLKeys returns a sorted list of dotted key paths from the TOML
// MetaData that were not decoded into the target struct. Sub-keys under
// AppSection.Secrets, BuildSecrets, Helm and Werf are excluded: those fields
// have interface values so TOML marks their children as undecoded by
// design. We identify them by checking that the name of the field appears at
// index 1 of the key path (i.e. directly under a section like "global" or
// "production", not nested inside another field).
func unknownTOMLKeys(md toml.MetaData) []string {
	unknown := []string{}
	for _, k := range md.Undecoded() {
		// k[0] = section name ("global", "stage", …)
		// k[1] = AppSection field name
		isUntypedField := len(k) >= 2 && slices.Contains([]string{"secrets", "build_secrets", "helm", "werf"}, k[1])
		if isUntypedField {
			continue
		}
		unknown = append(unknown, k.String())
	}
	sort.Strings(unknown)
	return unknown
}

// LoadAppConfig reads an app config file (TOML or YAML by extension).
// If a section sets desired_count but not replicas, the value is promoted to
// replicas so all downstream code only needs to consult AppSection.Replicas.
func LoadAppConfig(path string) (AppConfig, error) {
	var cfg AppConfig
	if err := LoadFile(path, &cfg); err != nil {
		return nil, err
	}
	for k, section := range cfg {
		if section.Replicas == nil && section.DesiredCount != nil {
			section.Replicas = section.DesiredCount
			cfg[k] = section
		}
	}
	return cfg, nil
}

// SecretRef is a normalized secret reference. Key is the JSON key within the
// Secrets Manager secret. When Secret is empty, the key resolves against the
// service's implicit shared or env secret. When Secret is non-empty, it names
// an external secret: a bare name appended to the ARN prefix, or a full
// arn:... ARN.
type SecretRef struct {
	Key    string
	Secret string
}

// NormalizeSecretRefs parses a raw secrets value from TOML config and returns
// a map of environment variable name to SecretRef. It accepts the same forms
// as NormalizeSecrets, plus an inline-table form for external references.
func NormalizeSecretRefs(raw any) (map[string]SecretRef, error) {
	if raw == nil {
		return nil, nil
	}
	switch v := raw.(type) {
	case []interface{}:
		out := make(map[string]SecretRef, len(v))
		for _, item := range v {
			s, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("secrets: expected string items, got %T", item)
			}
			out[s] = SecretRef{Key: s}
		}
		return out, nil
	case []string:
		out := make(map[string]SecretRef, len(v))
		for _, s := range v {
			out[s] = SecretRef{Key: s}
		}
		return out, nil
	case map[string]interface{}:
		out := make(map[string]SecretRef, len(v))
		for envVar, val := range v {
			switch tv := val.(type) {
			case string:
				out[envVar] = SecretRef{Key: tv}
			case map[string]interface{}:
				ref := SecretRef{Key: envVar}
				for k, kv := range tv {
					switch k {
					case "secret":
						s, ok := kv.(string)
						if !ok {
							return nil, fmt.Errorf("secrets: %q field \"secret\" must be a string, got %T", envVar, kv)
						}
						ref.Secret = s
					case "key":
						s, ok := kv.(string)
						if !ok {
							return nil, fmt.Errorf("secrets: %q field \"key\" must be a string, got %T", envVar, kv)
						}
						ref.Key = s
					default:
						return nil, fmt.Errorf("secrets: %q has unknown field %q", envVar, k)
					}
				}
				out[envVar] = ref
			default:
				return nil, fmt.Errorf("secrets: unsupported value type %T for %q", val, envVar)
			}
		}
		return out, nil
	case map[string]string:
		out := make(map[string]SecretRef, len(v))
		for envVar, key := range v {
			out[envVar] = SecretRef{Key: key}
		}
		return out, nil
	default:
		return nil, fmt.Errorf("secrets: unsupported type %T", raw)
	}
}

// NormalizeSecrets parses a raw secrets value from TOML config. External
// secret references (SecretRef.Secret != "") are rejected because build-time
// and legacy callers only support keys within the service's implicit secret.
func NormalizeSecrets(raw any) (map[string]string, error) {
	refs, err := NormalizeSecretRefs(raw)
	if err != nil {
		return nil, err
	}
	if refs == nil {
		return nil, nil
	}
	out := make(map[string]string, len(refs))
	for envVar, ref := range refs {
		if ref.Secret != "" {
			return nil, fmt.Errorf("secrets: external secret reference for %q is not supported here", envVar)
		}
		out[envVar] = ref.Key
	}
	return out, nil
}

// BuildSecretSpec describes one Docker BuildKit secret that ops will fetch from
// Secrets Manager at image build time and pass as --secret id=<ID>,src=<file>.
type BuildSecretSpec struct {
	// ID is the Docker --secret id (matches the id= in --mount=type=secret,id=).
	ID string
	// ARN is the base Secrets Manager secret ARN (no JSON key suffix).
	ARN string
	// JSONKey is the key to extract from the JSON blob stored in ARN.
	JSONKey string
}

// ResolveBuildSecretSpecs resolves the build_secrets fields from the app config
// into BuildSecretSpec triples using the same merge-with-override semantics as
// ResolveSecrets:
//
//   - Global keys NOT present in the env section → fetched from {arnPrefix}:{serviceName}/shared
//   - Env-specific keys → fetched from {arnPrefix}:{serviceName}/{env}
//   - If a key appears in both, the env version wins and the global entry is dropped
//   - Keys only in global are still included
//
// The returned slice is sorted by ID for deterministic --secret flag ordering.
func ResolveBuildSecretSpecs(appCfg AppConfig, env, serviceName, arnPrefix string) ([]BuildSecretSpec, error) {
	globalMap, err := NormalizeSecrets(appCfg["global"].BuildSecrets)
	if err != nil {
		return nil, fmt.Errorf("global.build_secrets: %w", err)
	}
	envMap, err := NormalizeSecrets(appCfg[env].BuildSecrets)
	if err != nil {
		return nil, fmt.Errorf("%s.build_secrets: %w", env, err)
	}

	sharedARN := arnPrefix + ":" + serviceName + "/shared"
	envARN := arnPrefix + ":" + serviceName + "/" + env

	specs := []BuildSecretSpec{}

	for id, jsonKey := range globalMap {
		if _, overridden := envMap[id]; !overridden {
			specs = append(specs, BuildSecretSpec{ID: id, ARN: sharedARN, JSONKey: jsonKey})
		}
	}
	for id, jsonKey := range envMap {
		specs = append(specs, BuildSecretSpec{ID: id, ARN: envARN, JSONKey: jsonKey})
	}

	sort.Slice(specs, func(i, j int) bool { return specs[i].ID < specs[j].ID })
	return specs, nil
}

// ResolveBuildArgs merges global and env-specific build_args maps.
// Env values override matching global keys; non-matching global keys are still
// included. Returns nil when neither section defines any build args.
func ResolveBuildArgs(appCfg AppConfig, env string) map[string]string {
	globalArgs := appCfg["global"].BuildArgs
	envArgs := appCfg[env].BuildArgs

	if len(globalArgs) == 0 && len(envArgs) == 0 {
		return nil
	}

	merged := make(map[string]string, len(globalArgs)+len(envArgs))
	for k, v := range globalArgs {
		merged[k] = v
	}
	for k, v := range envArgs {
		merged[k] = v
	}
	return merged
}
