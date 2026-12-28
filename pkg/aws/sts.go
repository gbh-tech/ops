package aws

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sts"
)

type CallerIdentityAPI interface {
	GetCallerIdentity(ctx context.Context, params *sts.GetCallerIdentityInput, optFns ...func(*sts.Options)) (*sts.GetCallerIdentityOutput, error)
}

func CheckAccount(ctx context.Context, client CallerIdentityAPI, want, env string) error {
	out, err := client.GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return fmt.Errorf("reading the account of the AWS credentials: %w", err)
	}
	got := aws.ToString(out.Account)
	if got != want {
		return fmt.Errorf(
			"the AWS credentials belong to account %s, but environment %q deploys to account %s (aws.accounts)",
			got, env, want,
		)
	}
	return nil
}

// IAMUserName returns the name of the IAM user of the AWS credentials. ok is
// false for another identity, such as an assumed role or the root user.
func IAMUserName(ctx context.Context, client CallerIdentityAPI) (name string, ok bool, err error) {
	out, err := client.GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return "", false, fmt.Errorf("reading the identity of the AWS credentials: %w", err)
	}
	name, ok = userNameFromARN(aws.ToString(out.Arn))
	return name, ok, nil
}

// userNameFromARN returns the user name of an IAM user ARN, such as
// "arn:aws:iam::123456789012:user/team/name". The name is the part after the
// last "/": the part before it is the path of the user.
func userNameFromARN(arn string) (string, bool) {
	parts := strings.SplitN(arn, ":", 6)
	if len(parts) != 6 || parts[0] != "arn" || parts[2] != "iam" {
		return "", false
	}
	resource := parts[5]
	if !strings.HasPrefix(resource, "user/") {
		return "", false
	}
	name := resource[strings.LastIndex(resource, "/")+1:]
	return name, name != ""
}
