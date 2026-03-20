package github

import (
	"github.com/fabio-sv/ops-cli/utils"
	"github.com/spf13/cobra"
)

var getPrsCmd = &cobra.Command{
	Use:   "get-prs",
	Short: "A brief description of your command",
	Long:  ``,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := utils.GetGitHubClient()
		if err != nil {
			return err
		}

		user, err := utils.GetCurrentUser(cmd.Context(), client)
		if err != nil {
			return err
		}

		prs, err := utils.GetPRsForUser(cmd.Context(), client, orgArg, *user.Login)
		if err != nil {
			return err
		}

		utils.LogData(prs)

		return nil
	},
}

func init() {
	GithubCmd.AddCommand(getPrsCmd)
}
