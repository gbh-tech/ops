package aws

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager/types"
)

func TestArnRegion(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"arn:aws:secretsmanager:eu-west-1:111111111111:secret:example/local":       "eu-west-1",
		"arn:aws:secretsmanager:us-east-1:111111111111:secret":                     "us-east-1",
		"arn:aws-us-gov:secretsmanager:us-gov-west-1:111111111111:secret:x-AbCdEf": "us-gov-west-1",
		"example/local":          "",
		"":                       "",
		"name:with:colons:in:it": "",
	}
	for in, want := range cases {
		if got := ArnRegion(in); got != want {
			t.Errorf("ArnRegion(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSecretReaderRegionFor(t *testing.T) {
	t.Parallel()

	reader := NewSecretReader("us-east-1", "")

	// An ARN in another region than the default goes to its own region.
	arn := "arn:aws:secretsmanager:eu-west-1:111111111111:secret:example/local"
	if got := reader.RegionFor(arn); got != "eu-west-1" {
		t.Errorf("RegionFor(ARN) = %q, want eu-west-1", got)
	}
	// A name has no region: it goes to the default region.
	if got := reader.RegionFor("example/pre-stable"); got != "us-east-1" {
		t.Errorf("RegionFor(name) = %q, want us-east-1", got)
	}
}

type fakeSecretValue struct {
	value  *string
	err    error
	gotIDs *[]string
}

func (f fakeSecretValue) GetSecretValue(_ context.Context, in *secretsmanager.GetSecretValueInput, _ ...func(*secretsmanager.Options)) (*secretsmanager.GetSecretValueOutput, error) {
	if f.gotIDs != nil {
		*f.gotIDs = append(*f.gotIDs, aws.ToString(in.SecretId))
	}
	if f.err != nil {
		return nil, f.err
	}
	return &secretsmanager.GetSecretValueOutput{SecretString: f.value}, nil
}

func TestFetchSecretObject(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		client    fakeSecretValue
		want      map[string]string
		wantFound bool
		wantErr   string
	}{
		{
			name:      "each key of the JSON object",
			client:    fakeSecretValue{value: aws.String(`{"API_TOKEN":"t","EMPTY":""}`)},
			want:      map[string]string{"API_TOKEN": "t", "EMPTY": ""},
			wantFound: true,
		},
		{
			name:      "empty object",
			client:    fakeSecretValue{value: aws.String(`{}`)},
			want:      map[string]string{},
			wantFound: true,
		},
		{
			name:   "the secret does not exist",
			client: fakeSecretValue{err: &types.ResourceNotFoundException{Message: aws.String("not found")}},
		},
		{
			name:    "no access is an error",
			client:  fakeSecretValue{err: errors.New("AccessDeniedException: not authorized")},
			wantErr: "AccessDeniedException",
		},
		{
			name:    "a value that is not a string",
			client:  fakeSecretValue{value: aws.String(`{"PORT":8080}`)},
			wantErr: `key "PORT"`,
		},
		{
			name:    "a value that is not an object",
			client:  fakeSecretValue{value: aws.String(`"plain"`)},
			wantErr: "is not a JSON object",
		},
		{
			name:    "the JSON value null",
			client:  fakeSecretValue{value: aws.String(`null`)},
			wantErr: "is not a JSON object",
		},
		{
			name:    "binary secret",
			client:  fakeSecretValue{},
			wantErr: "no string value",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, found, err := FetchSecretObject(context.Background(), tt.client, "example/personal")
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want it to contain %q", err, tt.wantErr)
				}
				if got != nil || found {
					t.Errorf("an error must return no values, got %v, found %v", got, found)
				}
				return
			}
			if err != nil {
				t.Fatalf("FetchSecretObject returned an error: %v", err)
			}
			if found != tt.wantFound || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("FetchSecretObject = %v, %v; want %v, %v", got, found, tt.want, tt.wantFound)
			}
		})
	}
}
