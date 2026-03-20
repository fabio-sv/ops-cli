package cluster

import (
	"log"

	"github.com/fabio-sv/ops-cli/utils"
	"github.com/spf13/cobra"
)

var (
	nameArg string
	portArg int
)

var ClusterCmd = &cobra.Command{
	Use:   "cluster",
	Short: "Root command for interacting with the EKS Clusters",
	Run: func(cmd *cobra.Command, args []string) {
		eksSvc := utils.SetupEksClient(cmd.Context(), utils.RegionArg)

		clusterDetails, err := utils.GetClusterDetails(cmd.Context(), eksSvc, nameArg)
		if err != nil {
			log.Fatal(err)
		}

		if err = utils.LogData(clusterDetails); err != nil {
			log.Fatal(err)
		}
	},
}

func init() {
	ClusterCmd.PersistentFlags().StringVarP(&nameArg, "name", "n", "afs1-c1", "Name of the cluster to connect to")
	ClusterCmd.PersistentFlags().IntVarP(&portArg, "port", "p", 8080, "port used to forward to the Kubernetes API")
}
