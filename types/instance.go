package types

import (
	"fmt"
	"strconv"
	"time"
)

type Instance struct {
	Id           string
	Name         string
	Age          time.Duration
	PrivateDns   string
	InstanceType string
	Architecture string
}

type GetClusterNodesResponse struct {
	Instances *[]Instance
}

func (i GetClusterNodesResponse) ColumnNames() []string {
	return []string{"ID", "NAME", "KUBE NODE", "INSTANCE TYPE", "ARCH", "AGE"}
}

func (i GetClusterNodesResponse) MaxColumnsWidths() []int {
	return []int{50, 50, 50, 50, 50, 50}
}

func (i GetClusterNodesResponse) Data() [][]string {
	var nodeData [][]string

	for _, node := range *i.Instances {
		nodeData = append(nodeData, []string{
			node.Id,
			node.Name,
			node.PrivateDns,
			node.InstanceType,
			node.Architecture,
			fmt.Sprintf("%sh", strconv.FormatFloat(node.Age.Abs().Hours(), 'f', 0, 64)),
		})
	}

	return nodeData
}
