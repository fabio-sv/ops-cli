package github

import (
	"github.com/spf13/cobra"
)

var orgArg string

var GithubCmd = &cobra.Command{
	Use:   "github",
	Short: "Root command for performing actions against GitHub",
	Long:  ``,
}

func init() {
	GithubCmd.PersistentFlags().StringVarP(&orgArg, "org", "g", "fabio-sv", "Specifies which GitHub organisation to use")
}
