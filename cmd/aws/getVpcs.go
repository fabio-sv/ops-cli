package aws

import (
	"context"
	"log"
	"sync"

	"github.com/fabio-sv/ops-cli/types"
	"github.com/fabio-sv/ops-cli/utils"
	"github.com/spf13/cobra"
	"golang.org/x/sync/errgroup"
)

var getVpcsCmd = &cobra.Command{
	Use:   "get-vpcs",
	Short: "Gets all your VPCs within a region",
	Long:  ``,
	Run: func(cmd *cobra.Command, args []string) {
		if err := handleGetVpcsCmd(cmd.Context(), utils.RegionArg); err != nil {
			log.Fatal(err)
		}
	},
}

func handleGetVpcsCmd(ctx context.Context, region string) error {
	profiles := []string{""} // Empty string to include current profile
	for _, profile := range AccountsArg {
		profiles = append(profiles, profile)
	}

	g, ctx := errgroup.WithContext(ctx)

	var (
		vpcs []types.VPC
		mu   sync.Mutex
	)

	for _, profile := range profiles {
		g.Go(func() error {
			accountName, err := utils.GetAccountName(ctx, region, profile)
			if err != nil {
				return err
			}

			resp, err := utils.GetVpcs(ctx, region, profile, *accountName)
			if err != nil {
				return err
			}

			mu.Lock()
			vpcs = append(vpcs, *resp...)
			mu.Unlock()

			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return err
	}

	utils.LogData(types.GetVpcsResponse{Vpcs: &vpcs})
	return nil
}

func init() {
	AwsCmd.AddCommand(getVpcsCmd)
}
