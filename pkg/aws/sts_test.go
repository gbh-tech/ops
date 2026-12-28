package aws

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sts"
)

type fakeCallerIdentity struct {
	account string
	arn     string
	err     error
}

func (f fakeCallerIdentity) GetCallerIdentity(context.Context, *sts.GetCallerIdentityInput, ...func(*sts.Options)) (*sts.GetCallerIdentityOutput, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &sts.GetCallerIdentityOutput{Account: aws.String(f.account), Arn: aws.String(f.arn)}, nil
}

func TestCheckAccount(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		client  fakeCallerIdentity
		wantErr string
	}{
		{name: "same account", client: fakeCallerIdentity{account: "222222222222"}},
		{
			name:    "another account",
			client:  fakeCallerIdentity{account: "333333333333"},
			wantErr: `belong to account 333333333333, but environment "stage" deploys to account 222222222222`,
		},
		{
			name:    "credentials cannot be read",
			client:  fakeCallerIdentity{err: errors.New("no credentials")},
			wantErr: "reading the account of the AWS credentials: no credentials",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := CheckAccount(context.Background(), tt.client, "222222222222", "stage")
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("CheckAccount() error = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("CheckAccount() error = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestIAMUserName(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		arn      string
		wantName string
		wantOK   bool
	}{
		{name: "IAM user", arn: "arn:aws:iam::222222222222:user/ana", wantName: "ana", wantOK: true},
		{name: "IAM user with a path", arn: "arn:aws:iam::222222222222:user/team/dev/ana", wantName: "ana", wantOK: true},
		{name: "user name with a dot and an at sign", arn: "arn:aws:iam::222222222222:user/ana@example.com", wantName: "ana@example.com", wantOK: true},
		{name: "another partition", arn: "arn:aws-cn:iam::222222222222:user/ana", wantName: "ana", wantOK: true},
		{name: "assumed role", arn: "arn:aws:sts::222222222222:assumed-role/Developer/ana"},
		{name: "root user", arn: "arn:aws:iam::222222222222:root"},
		{name: "IAM role", arn: "arn:aws:iam::222222222222:role/user/ana"},
		{name: "not an ARN", arn: "ana"},
		{name: "empty", arn: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			name, ok, err := IAMUserName(context.Background(), fakeCallerIdentity{arn: tt.arn})
			if err != nil || name != tt.wantName || ok != tt.wantOK {
				t.Errorf("IAMUserName() = %q, %v, %v; want %q, %v, nil", name, ok, err, tt.wantName, tt.wantOK)
			}
		})
	}

	_, _, err := IAMUserName(context.Background(), fakeCallerIdentity{err: errors.New("no credentials")})
	if err == nil || !strings.Contains(err.Error(), "reading the identity of the AWS credentials: no credentials") {
		t.Errorf("error = %v, want the error of the STS call", err)
	}
}
