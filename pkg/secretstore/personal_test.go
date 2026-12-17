package secretstore

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"ops/pkg/config"
)

// fakePersonal records the calls of a personalSource.
type fakePersonal struct {
	user          string
	notUser       bool
	identityErr   error
	values        map[string]string
	missing       bool
	fetchErr      error
	identityCalls int
	fetchedIDs    []string
}

func (f *fakePersonal) source(template, override string) personalSource {
	return personalSource{
		template:  template,
		override:  override,
		arnPrefix: "arn:aws:secretsmanager:us-east-1:111111111111:secret",
		identity: func(context.Context) (string, bool, error) {
			f.identityCalls++
			return f.user, !f.notUser, f.identityErr
		},
		fetch: func(_ context.Context, secretID string) (map[string]string, bool, error) {
			f.fetchedIDs = append(f.fetchedIDs, secretID)
			if f.fetchErr != nil {
				return nil, false, f.fetchErr
			}
			return f.values, !f.missing, nil
		},
	}
}

const testArnPrefix = "arn:aws:secretsmanager:us-east-1:111111111111:secret:"

func TestPersonalOff(t *testing.T) {
	t.Parallel()

	fake := &fakePersonal{user: "ana", values: map[string]string{"A": "1"}}
	// The override alone does not turn the personal secret on.
	got, err := fake.source("", "personal/other").read(context.Background())
	if err != nil || !reflect.DeepEqual(got, Personal{}) {
		t.Errorf("read = %+v, %v; want an empty result", got, err)
	}
	if fake.identityCalls != 0 || len(fake.fetchedIDs) != 0 {
		t.Errorf("a config without a personal secret must make no call, got %d identity calls and the reads %v", fake.identityCalls, fake.fetchedIDs)
	}
}

func TestPersonalReadsTheSecretOfTheUser(t *testing.T) {
	t.Parallel()

	fake := &fakePersonal{user: "ana", values: map[string]string{"API_TOKEN": "mine", "EXTRA": "x"}}
	got, err := fake.source("personal/{user}", "").read(context.Background())
	if err != nil {
		t.Fatalf("read returned an error: %v", err)
	}
	want := Personal{Name: "personal/ana", Values: map[string]string{"API_TOKEN": "mine", "EXTRA": "x"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("read = %+v, want %+v", got, want)
	}
	if !reflect.DeepEqual(fake.fetchedIDs, []string{testArnPrefix + "personal/ana"}) {
		t.Errorf("reads = %v, want one read of the partial ARN", fake.fetchedIDs)
	}
}

func TestPersonalSecretID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		template string
		override string
		user     string
		wantID   string
		wantUser int
	}{
		{
			name:     "a name without a placeholder needs no identity",
			template: "personal/shared", wantID: testArnPrefix + "personal/shared",
		},
		{
			name:     "the override replaces the name and needs no identity",
			template: "personal/{user}", override: "personal/role-ana",
			wantID: testArnPrefix + "personal/role-ana",
		},
		{
			name:     "an override with a full ARN stays as it is",
			template: "personal/{user}", override: "arn:aws:secretsmanager:eu-west-1:333333333333:secret:mine-AbCdEf",
			wantID: "arn:aws:secretsmanager:eu-west-1:333333333333:secret:mine-AbCdEf",
		},
		{
			// A partial ARN cannot identify a name that ends in a hyphen and
			// six characters, so the name alone identifies the secret.
			name:     "a user name that looks like a random suffix",
			template: "personal/{user}", user: "ana-miller",
			wantID: "personal/ana-miller", wantUser: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			fake := &fakePersonal{user: tt.user, values: map[string]string{}}
			if _, err := fake.source(tt.template, tt.override).read(context.Background()); err != nil {
				t.Fatalf("read returned an error: %v", err)
			}
			if !reflect.DeepEqual(fake.fetchedIDs, []string{tt.wantID}) {
				t.Errorf("reads = %v, want [%s]", fake.fetchedIDs, tt.wantID)
			}
			if fake.identityCalls != tt.wantUser {
				t.Errorf("identity calls = %d, want %d", fake.identityCalls, tt.wantUser)
			}
		})
	}
}

func TestPersonalWithoutASecret(t *testing.T) {
	t.Parallel()

	fake := &fakePersonal{user: "ana", missing: true}
	got, err := fake.source("personal/{user}", "").read(context.Background())
	if err != nil {
		t.Fatalf("a developer without a personal secret is not an error: %v", err)
	}
	if got.Name != "personal/ana" || got.Values != nil || got.Skipped != "" {
		t.Errorf("read = %+v, want the name and no values", got)
	}
}

func TestPersonalSkipsAnIdentityThatIsNotAUser(t *testing.T) {
	t.Parallel()

	fake := &fakePersonal{notUser: true}
	got, err := fake.source("personal/{user}", "").read(context.Background())
	if err != nil {
		t.Fatalf("read returned an error: %v", err)
	}
	if got.Values != nil || !strings.Contains(got.Skipped, PersonalSecretEnvVar) {
		t.Errorf("read = %+v, want a skip that names %s", got, PersonalSecretEnvVar)
	}
	if len(fake.fetchedIDs) != 0 {
		t.Errorf("reads = %v, want no read", fake.fetchedIDs)
	}
}

func TestPersonalErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		fake    *fakePersonal
		wantErr string
	}{
		{
			name:    "the identity call fails",
			fake:    &fakePersonal{identityErr: errors.New("no credentials")},
			wantErr: "no credentials",
		},
		{
			name:    "the read fails",
			fake:    &fakePersonal{user: "ana", fetchErr: errors.New("AccessDeniedException")},
			wantErr: "reading the personal secret personal/ana: AccessDeniedException",
		},
		{
			name:    "a key that is not a variable name",
			fake:    &fakePersonal{user: "ana", values: map[string]string{"API TOKEN": "x"}},
			wantErr: `the key "API TOKEN", which is not a variable name`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := tt.fake.source("personal/{user}", "").read(context.Background())
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %v, want it to contain %q", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, Personal{}) {
				t.Errorf("an error must return no values, got %+v", got)
			}
		})
	}
}

func TestForConfigPersonal(t *testing.T) {
	t.Parallel()

	aws := config.AWSConfig{Region: "us-east-1", AccountId: "111111111111"}

	store, err := ForConfig(&config.OpsConfig{AWS: aws})
	if err != nil {
		t.Fatalf("ForConfig returned an error: %v", err)
	}
	if store.HasPersonal() {
		t.Error("a config without secrets.personal must have no personal secret")
	}
	if got, err := store.Personal(context.Background()); err != nil || !reflect.DeepEqual(got, Personal{}) {
		t.Errorf("Personal = %+v, %v; want an empty result and no call", got, err)
	}

	store, err = ForConfig(&config.OpsConfig{
		AWS:     aws,
		Secrets: config.SecretsConfig{Personal: config.PersonalSecretConfig{Name: "personal/{user}"}},
	})
	if err != nil {
		t.Fatalf("ForConfig returned an error: %v", err)
	}
	if !store.HasPersonal() {
		t.Error("a config with secrets.personal.name must have a personal secret")
	}

	_, err = ForConfig(&config.OpsConfig{
		AWS: aws,
		Secrets: config.SecretsConfig{
			Provider:    config.SecretsProviderOnePassword,
			OnePassword: config.OnePasswordConfig{Vault: "dev"},
			Personal:    config.PersonalSecretConfig{Name: "personal/{user}"},
		},
	})
	if err == nil || !strings.Contains(err.Error(), "secrets.personal") {
		t.Errorf("error = %v, want one that rejects secrets.personal with 1password", err)
	}
}
