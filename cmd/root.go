package cmd

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"

	"github.com/fabio-sv/ops-cli/cmd/aws"
	"github.com/fabio-sv/ops-cli/cmd/cluster"
	"github.com/fabio-sv/ops-cli/cmd/github"
	"github.com/fabio-sv/ops-cli/utils"
)

var RootCmd = &cobra.Command{
	Use:   "ops",
	Short: "CLI to assist with operating cloud environments",
	Long:  `Assist with connecting to the private EKS clusters, getting AWS resources etc.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		switch utils.FormatArg {
		case "text", "json", "yaml":
		default:
			return fmt.Errorf("invalid --output: %s (want text|json|yaml)\n", utils.FormatArg)
		}

		return nil
	},
}

func Execute() {
	f, err := tea.LogToFile("debug.log", "debug")
	if err != nil {
		fmt.Println("fatal:", err)
		os.Exit(1)
	}
	defer f.Close()

	err = RootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	RootCmd.PersistentFlags().StringVarP(&utils.RegionArg, "region", "r", "af-south-1", "AWS Region to use")
	RootCmd.PersistentFlags().StringVarP(&utils.FormatArg, "output", "o", "text", "output format (text|json|yaml)")

	RootCmd.AddCommand(cluster.ClusterCmd)
	RootCmd.AddCommand(aws.AwsCmd)
	RootCmd.AddCommand(github.GithubCmd)
}
