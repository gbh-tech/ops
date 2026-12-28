package aws

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager/types"
)

// SecretValueAPI is the Secrets Manager call that reads the value of a
// secret.
type SecretValueAPI interface {
	GetSecretValue(ctx context.Context, params *secretsmanager.GetSecretValueInput, optFns ...func(*secretsmanager.Options)) (*secretsmanager.GetSecretValueOutput, error)
}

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

// FetchSecretObject fetches the secret and returns each key of its JSON value.
// found is false, with no error, when the secret does not exist or has no
// current value. Each other failure is an error, for example a caller that
// has no access.
func FetchSecretObject(ctx context.Context, client SecretValueAPI, secretID string) (values map[string]string, found bool, err error) {
	out, err := client.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(secretID),
	})
	if err != nil {
		var notFound *types.ResourceNotFoundException
		if errors.As(err, &notFound) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("fetching secret %q: %w", secretID, err)
	}
	if out.SecretString == nil {
		return nil, false, fmt.Errorf("secret %q has no string value (binary secrets are not supported)", secretID)
	}
	values, err = parseSecretObject(secretID, *out.SecretString)
	if err != nil {
		return nil, false, err
	}
	return values, true, nil
}

// parseSecretObject returns the keys of the JSON value of a secret. The value
// must be a JSON object, and each of its values must be a string.
func parseSecretObject(secretID, value string) (map[string]string, error) {
	blob := map[string]any{}
	if err := json.Unmarshal([]byte(value), &blob); err != nil {
		return nil, fmt.Errorf("secret %q is not a JSON object: %w", secretID, err)
	}
	// The JSON value null gives a nil map and no error. The object {} gives
	// an empty map.
	if blob == nil {
		return nil, fmt.Errorf("secret %q is not a JSON object: the value is null", secretID)
	}
	result := make(map[string]string, len(blob))
	for key, raw := range blob {
		str, ok := raw.(string)
		if !ok {
			return nil, fmt.Errorf("key %q in secret %s is not a string value (got %T)", key, secretID, raw)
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
	return FetchSecretKeys(ctx, r.client(ctx, secretID), secretID, keys)
}

// FetchObject returns each key of the JSON value of the secret. See
// FetchSecretObject.
func (r *SecretReader) FetchObject(ctx context.Context, secretID string) (map[string]string, bool, error) {
	return FetchSecretObject(ctx, r.client(ctx, secretID), secretID)
}

// client returns the client of the region that a read of secretID goes to.
func (r *SecretReader) client(ctx context.Context, secretID string) *secretsmanager.Client {
	region := r.RegionFor(secretID)
	client, ok := r.clients[region]
	if !ok {
		client = NewSecretsManagerClient(NewAWSConfig(ctx, region, r.profile))
		r.clients[region] = client
	}
	return client
}
