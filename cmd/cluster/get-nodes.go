package cluster

import (
	"log"

	"github.com/fabio-sv/ops-cli/utils"
	"github.com/spf13/cobra"
)

var getNodesCmd = &cobra.Command{
	Use:   "get-nodes",
	Short: "Gets all nodes attached to the cluster",
	Run: func(cmd *cobra.Command, args []string) {
		nodes, err := utils.GetClusterNodes(nameArg, utils.RegionArg)
		if err != nil {
			log.Fatal(err)
		}

		if err = utils.LogData(nodes); err != nil {
			log.Fatal(err)
		}
	},
}

func init() {
	ClusterCmd.AddCommand(getNodesCmd)
}
