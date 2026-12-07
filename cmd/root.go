package cmd

import (
	"ops/cmd/catalog"
	configcmd "ops/cmd/config"
	"ops/cmd/deploy"
	"ops/cmd/drift"
	ecscmd "ops/cmd/ecs"
	"ops/cmd/env"
	"ops/cmd/git"
	imagecmd "ops/cmd/image"
	"ops/cmd/kube"
	localcmd "ops/cmd/local"
	"ops/cmd/registry"
	reviewappcmd "ops/cmd/reviewapp"
	"ops/cmd/secrets"
	"os"

	"github.com/spf13/cobra"
)

var Version string = "dev"

var rootCmd = &cobra.Command{
	Use:     "ops",
	Short:   "An all-purpose deployment automation tool tailored for DevOps & SRE",
	Version: Version,
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

// Help groups of the root command. Cobra prints one heading per group in
// "ops --help". A command with no entry in commandGroups goes under
// "Additional Commands".
const (
	groupDeploy    = "deploy"
	groupOperate   = "operate"
	groupInspect   = "inspect"
	groupImages    = "images"
	groupSecrets   = "secrets"
	groupReviewApp = "reviewapp"
	groupLocal     = "local"
)

var commandGroups = map[string]string{
	"deploy":         groupDeploy,
	"render":         groupDeploy,
	"wait":           groupDeploy,
	"rollback":       groupDeploy,
	"db-migrate":     groupDeploy,
	"cleanup":        groupDeploy,
	"destroy":        groupDeploy,
	"status":         groupOperate,
	"logs":           groupOperate,
	"run":            groupOperate,
	"schedule-run":   groupOperate,
	"port-forward":   groupOperate,
	"db-proxy":       groupOperate,
	"config":         groupInspect,
	"catalog":        groupInspect,
	"drift":          groupInspect,
	"vars":           groupInspect,
	"build":          groupImages,
	"push":           groupImages,
	"registry-login": groupImages,
	"kube-config":    groupImages,
	"secrets":        groupSecrets,
	"reviewapp":      groupReviewApp,
	"local":          groupLocal,
}

func init() {
	configcmd.RegisterGlobalFlags(rootCmd)

	rootCmd.AddGroup(
		&cobra.Group{ID: groupDeploy, Title: "Deploy:"},
		&cobra.Group{ID: groupOperate, Title: "Operate:"},
		&cobra.Group{ID: groupInspect, Title: "Inspect:"},
		&cobra.Group{ID: groupImages, Title: "Images and access:"},
		&cobra.Group{ID: groupSecrets, Title: "Secrets:"},
		&cobra.Group{ID: groupReviewApp, Title: "Review apps:"},
		&cobra.Group{ID: groupLocal, Title: "Local environment:"},
	)

	rootCmd.AddCommand(configcmd.Command)
	rootCmd.AddCommand(catalog.Command)
	rootCmd.AddCommand(env.Command)
	rootCmd.AddCommand(kube.ConfigCommand)
	rootCmd.AddCommand(git.GetTicketIDCommand)
	rootCmd.AddCommand(git.TagCleanerCommand)
	rootCmd.AddCommand(registry.LoginCommand)
	rootCmd.AddCommand(deploy.Command)
	rootCmd.AddCommand(drift.Command)
	rootCmd.AddCommand(ecscmd.Command)
	rootCmd.AddCommand(secrets.Command)
	rootCmd.AddCommand(imagecmd.BuildCommand)
	rootCmd.AddCommand(imagecmd.PushCommand)
	rootCmd.AddCommand(reviewappcmd.Command)
	rootCmd.AddCommand(localcmd.Command)
	rootCmd.AddCommand(deploy.DestroyCommand)

	for _, c := range ecscmd.TopLevelCommands() {
		if c.Name() == "render" {
			// "ops render" also runs "werf render" when the config selects werf.
			deploy.UseBackend(c, "render", []string{"app", "tag", "app-config"})
		}
		rootCmd.AddCommand(c)
	}

	for _, c := range rootCmd.Commands() {
		if id, ok := commandGroups[c.Name()]; ok {
			c.GroupID = id
		}
	}
}
