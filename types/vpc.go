package types

type VPC struct {
	AccountName string `json:"accountName"`
	VpcName     string `json:"vpcName"`
	VpcId       string `json:"vpcId"`
	CidrBlock   string `json:"cidrBlock"`
}

type GetVpcsResponse struct {
	Vpcs *[]VPC
}

func (i GetVpcsResponse) ColumnNames() []string {
	return []string{"ID", "NAME", "CIDR", "ACCOUNT"}
}

func (i GetVpcsResponse) MaxColumnsWidths() []int {
	return []int{50, 50, 50, 50}
}

func (i GetVpcsResponse) Data() [][]string {
	var nodeData [][]string

	for _, node := range *i.Vpcs {
		nodeData = append(nodeData, []string{
			node.VpcId,
			node.VpcName,
			node.CidrBlock,
			node.AccountName,
		})
	}

	return nodeData
}
