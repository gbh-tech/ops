package aws

import "testing"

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
