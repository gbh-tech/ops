package deploy

import "github.com/spf13/cobra"

// Command is the "ops deploy" parent command. It holds the werf subcommand.
// ECS deployments use "ops ecs deploy".
var Command = &cobra.Command{
	Use:   "deploy",
	Short: "Deployment commands for werf (for ECS, use \"ops ecs deploy\")",
}

func init() {
	Command.AddCommand(WerfCommand)
}
