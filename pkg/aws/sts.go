package aws

import (
	"context"
	"fmt"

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
