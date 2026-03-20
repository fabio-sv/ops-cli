package aws

import (
	"github.com/spf13/cobra"
)

var AccountsArg []string

var AwsCmd = &cobra.Command{
	Use:   "aws",
	Short: "Root command for performing actions against AWS",
}

func init() {
	AwsCmd.PersistentFlags().StringSliceVarP(&AccountsArg, "accounts", "a", []string{},
		"Additional accounts to perform command against, in conjunction with the current account.")
}
