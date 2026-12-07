package aws

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
)

// NewSecretsManagerClient returns a Secrets Manager client using the given AWS
// config. Pass the result of NewAWSConfig to satisfy the aws.Config parameter.
func NewSecretsManagerClient(cfg aws.Config) *secretsmanager.Client {
	return secretsmanager.NewFromConfig(cfg)
}

// FetchSecretKeys fetches secretARN from Secrets Manager, parses the JSON
// value, and returns the plaintext string for each key in keys.
//
// The secret value must be a JSON object. Non-string values and missing keys
// both produce descriptive errors.
func FetchSecretKeys(ctx context.Context, client *secretsmanager.Client, secretARN string, keys []string) (map[string]string, error) {
	out, err := client.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(secretARN),
	})
	if err != nil {
		return nil, fmt.Errorf("fetching secret %q: %w", secretARN, err)
	}

	if out.SecretString == nil {
		return nil, fmt.Errorf("secret %q has no string value (binary secrets are not supported)", secretARN)
	}

	blob := map[string]any{}
	if err := json.Unmarshal([]byte(*out.SecretString), &blob); err != nil {
		return nil, fmt.Errorf("secret %q is not a JSON object: %w", secretARN, err)
	}

	result := make(map[string]string, len(keys))
	for _, key := range keys {
		raw, ok := blob[key]
		if !ok {
			return nil, fmt.Errorf("key %q not found in secret %s", key, secretARN)
		}
		str, ok := raw.(string)
		if !ok {
			return nil, fmt.Errorf("key %q in secret %s is not a string value (got %T)", key, secretARN, raw)
		}
		result[key] = str
	}
	return result, nil
}

// ArnRegion returns the region of an ARN, or of an ARN prefix such as
// "arn:aws:secretsmanager:us-east-1:123456789012:secret". It returns "" for a
// value that is not an ARN, such as a secret name.
func ArnRegion(arn string) string {
	parts := strings.Split(arn, ":")
	if len(parts) < 4 || parts[0] != "arn" {
		return ""
	}
	return parts[3]
}

// SecretReader reads secrets from Secrets Manager with one client for each
// region. A Secrets Manager request must go to the region of the secret, and
// the SDK takes the endpoint from the client, not from the secret ARN.
type SecretReader struct {
	defaultRegion string
	profile       string
	clients       map[string]*secretsmanager.Client
}

// NewSecretReader returns a reader. defaultRegion is the region of a secret
// that a name identifies; a secret that an ARN identifies uses the region of
// its ARN. The reader makes each client on the first read that needs it.
func NewSecretReader(defaultRegion, profile string) *SecretReader {
	return &SecretReader{
		defaultRegion: defaultRegion,
		profile:       profile,
		clients:       map[string]*secretsmanager.Client{},
	}
}

// RegionFor returns the region that a read of secretID goes to.
func (r *SecretReader) RegionFor(secretID string) string {
	if region := ArnRegion(secretID); region != "" {
		return region
	}
	return r.defaultRegion
}

// FetchKeys returns the plaintext string of each key in keys from the JSON
// value of the secret. See FetchSecretKeys.
func (r *SecretReader) FetchKeys(ctx context.Context, secretID string, keys []string) (map[string]string, error) {
	region := r.RegionFor(secretID)
	client, ok := r.clients[region]
	if !ok {
		client = NewSecretsManagerClient(NewAWSConfig(ctx, region, r.profile))
		r.clients[region] = client
	}
	return FetchSecretKeys(ctx, client, secretID, keys)
}
