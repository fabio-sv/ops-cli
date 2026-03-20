package utils

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/aws/aws-sdk-go-v2/service/eks"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"

	custom "github.com/fabio-sv/ops-cli/types"
)

type AccountDetails struct {
	AccountId   string
	AccountName string
}

type AccountInfo struct {
	Id   string
	Name string
}

type ClusterInfo struct {
	Endpoint string
}

type Ec2Info struct {
	Instances []custom.Instance
}

type ClusterDetails struct {
	Arn             *string    `json:"arn"`
	Name            *string    `json:"name"`
	Endpoint        *string    `json:"endpoint"`
	PlatformVersion *string    `json:"platformVersion"`
	K8sVersion      *string    `json:"k8sVersion"`
	CreationTime    *time.Time `json:"creationTime"`
}

func SetupStsClient(ctx context.Context, region string, profile string) *sts.Client {
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region), config.WithSharedConfigProfile(profile))
	if err != nil {
		log.Fatalf("unable to load SDK config, %v", err)
	}

	return sts.NewFromConfig(cfg)
}

func SetupIamClient(ctx context.Context, region string, profile string) *iam.Client {
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region), config.WithSharedConfigProfile(profile))
	if err != nil {
		log.Fatalf("unable to load SDK config, %v", err)
	}

	return iam.NewFromConfig(cfg)
}

func SetupEksClient(ctx context.Context, region string) *eks.Client {
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		log.Fatalf("unable to load SDK config, %v", err)
	}

	return eks.NewFromConfig(cfg)
}

func SetupEc2Client(ctx context.Context, region string, profile string) *ec2.Client {
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region), config.WithSharedConfigProfile(profile))
	if err != nil {
		log.Fatalf("unable to load SDK config, %v", err)
	}

	return ec2.NewFromConfig(cfg)
}

func ConnectToCluster(ctx context.Context, region string, clusterName string, port int) tea.Cmd {
	return func() tea.Msg {
		stsSvc := SetupStsClient(ctx, region, "")
		iamSvc := SetupIamClient(ctx, region, "")
		eksSvc := SetupEksClient(ctx, region)
		ec2Svc := SetupEc2Client(ctx, region, "")

		if isPortBusy(port) {
			return fmt.Errorf("Port %d is busy, please clean it up or choose a different port", port)
		}

		accountId, accountName, err := GetAccountDetails(ctx, stsSvc, iamSvc)
		if err != nil {
			return err
		}

		clusterEndpoint, err := GetClusterEndpoint(ctx, eksSvc, clusterName)
		if err != nil {
			return err
		}

		bastionHostId, err := getBastionHostId(ctx, ec2Svc, clusterName)
		if err != nil {
			return err
		}

		if err = startSsmSession(ctx, *bastionHostId, *clusterEndpoint, region, port); err != nil {
			return err
		}

		if err := updateKubeConfig(*accountId, clusterName, region, port); err != nil {
			return err
		}

		if err := apiConnectivityEstablished(ctx); err != nil {
			return err
		}

		return AccountDetails{
			AccountId:   *accountId,
			AccountName: *accountName,
		}
	}

}

func isPortBusy(port int) bool {
	time.Sleep(time.Millisecond * 500)
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))

	if err != nil {
		return true
	}

	defer listener.Close()
	return false
}

func GetAccountName(ctx context.Context, region, account string) (*string, error) {
	iamSvc := SetupIamClient(ctx, region, account)

	resp, err := iamSvc.ListAccountAliases(ctx, &iam.ListAccountAliasesInput{})
	if err != nil {
		return nil, err
	}

	accountName := resp.AccountAliases[0]

	return &accountName, nil
}

func GetAccountDetails(ctx context.Context, stsSvc *sts.Client, IamSvc *iam.Client) (*string, *string, error) {
	iamResp, err := IamSvc.ListAccountAliases(ctx, &iam.ListAccountAliasesInput{})
	if err != nil {
		return nil, nil, fmt.Errorf("Unable to get account aliases from AWS: %s", err.Error())
	}

	accountName := iamResp.AccountAliases[0]

	stsResp, err := stsSvc.GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return nil, nil, fmt.Errorf("Unable to get caller identity from AWS: %s", err.Error())
	}

	accountId := stsResp.Account

	return accountId, &accountName, nil
}

func GetClusterDetails(ctx context.Context, eksSvc *eks.Client, clusterName string) (*ClusterDetails, error) {
	resp, err := eksSvc.DescribeCluster(ctx, &eks.DescribeClusterInput{
		Name: &clusterName,
	})
	if err != nil {
		return nil, fmt.Errorf("Unable to describe cluster with name %s: %s", clusterName, err.Error())
	}

	clusterDetails := ClusterDetails{
		Arn:             resp.Cluster.Arn,
		Name:            resp.Cluster.Name,
		Endpoint:        resp.Cluster.Endpoint,
		PlatformVersion: resp.Cluster.PlatformVersion,
		K8sVersion:      resp.Cluster.Version,
		CreationTime:    resp.Cluster.CreatedAt,
	}

	return &clusterDetails, nil
}

func GetClusterEndpoint(ctx context.Context, eksSvc *eks.Client, clusterName string) (*string, error) {
	resp, err := GetClusterDetails(ctx, eksSvc, clusterName)
	if err != nil {
		return nil, err
	}

	endpoint := strings.TrimPrefix(*resp.Endpoint, "https://")

	return &endpoint, nil
}

func getBastionHostId(ctx context.Context, svc *ec2.Client, clusterName string) (*string, error) {
	resp, err := svc.DescribeInstances(ctx, &ec2.DescribeInstancesInput{
		Filters: []types.Filter{
			{Name: aws.String("tag:Name"), Values: []string{fmt.Sprintf("bastion-%s", clusterName)}},
			{Name: aws.String("instance-state-name"), Values: []string{"running"}},
		},
	})
	if err != nil {
		return nil, err
	}

	bastionHostId := resp.Reservations[0].Instances[0].InstanceId

	return bastionHostId, nil
}

func startSsmSession(ctx context.Context, instanceId string, clusterEndpoint string, region string, port int) error {
	logFile := fmt.Sprintf("/tmp/ssm-session-%d.log", port)

	f, err := os.Create(logFile)
	if err != nil {
		return err
	}

	cmd := exec.CommandContext(
		ctx,
		"aws",
		"ssm",
		"start-session",
		"--target", instanceId,
		"--document-name", "AWS-StartPortForwardingSessionToRemoteHost",
		"--parameters",
		fmt.Sprintf("host=%s,portNumber=443,localPortNumber=%d", clusterEndpoint, port),
		"--region",
		region,
	)

	cmd.Stdin = os.Stdin
	cmd.Stdout = f
	cmd.Stderr = f

	if err := cmd.Start(); err != nil {
		return err
	}

	addr := fmt.Sprintf("localhost:%d", port)

	timeout := time.After(20 * time.Second)
	tick := time.Tick(300 * time.Millisecond)

	for {
		select {

		case <-timeout:
			return errors.New("timeout waiting for SSM tunnel to open")

		case <-tick:
			conn, err := net.DialTimeout("tcp", addr, time.Second)
			if err == nil {
				conn.Close()

				return nil
			}
		}
	}
}

func updateKubeConfig(accountId string, clusterName string, region string, port int) error {
	err := exec.Command(
		"aws",
		"eks",
		"update-kubeconfig",
		"--name",
		clusterName,
		"--region",
		region,
	).Run()
	if err != nil {
		return err
	}

	kubeconfigPath := filepath.Join(os.Getenv("HOME"), ".kube", "config")

	config, err := clientcmd.LoadFromFile(kubeconfigPath)
	if err != nil {
		return err
	}

	clusterArn := fmt.Sprintf("arn:aws:eks:%s:%s:cluster/%s", region, accountId, clusterName)
	updated := false

	for name, cluster := range config.Clusters {
		if name == clusterArn {
			cluster.Server = fmt.Sprintf("https://localhost:%v", port)
			cluster.InsecureSkipTLSVerify = true

			cluster.CertificateAuthority = ""
			cluster.CertificateAuthorityData = nil

			updated = true
		}
	}

	if updated {
		return clientcmd.WriteToFile(*config, kubeconfigPath)
	}

	return errors.New("Failed to update kubeconfig file.")
}

func apiConnectivityEstablished(ctx context.Context) error {
	kubeconfigPath := filepath.Join(os.Getenv("HOME"), ".kube", "config")

	config, err := clientcmd.BuildConfigFromFlags("", kubeconfigPath)
	if err != nil {
		return err
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return err
	}

	_, err = clientset.CoreV1().Namespaces().List(ctx, v1.ListOptions{})
	if err != nil {
		return err
	}

	return nil
}

func GetInstancesByTag(clusterName string, tag string, region string) (*[]custom.Instance, error) {
	cfg, err := config.LoadDefaultConfig(context.Background(), config.WithRegion(region))
	if err != nil {
		log.Fatalf("unable to load SDK config, %s", err)
	}

	ec2Svc := ec2.NewFromConfig(cfg)

	var instances []custom.Instance

	nodes, err := ec2Svc.DescribeInstances(context.Background(), &ec2.DescribeInstancesInput{
		Filters: []types.Filter{
			{
				Name:   aws.String(tag),
				Values: []string{clusterName},
			},
			{
				Name:   aws.String("instance-state-name"),
				Values: []string{"running"},
			},
		},
	})
	if err != nil {
		return nil, err
	}

	for _, reservation := range nodes.Reservations {
		for _, instance := range reservation.Instances {
			var instanceNameTag string
			var isBastion bool
			for _, tag := range instance.Tags {
				if *tag.Key == "Bastion" {
					isBastion = true
					continue
				}

				if *tag.Key == "Name" {
					instanceNameTag = *tag.Value
					continue
				}
			}

			if isBastion {
				continue
			}

			instances = append(instances, custom.Instance{
				Id:           *instance.InstanceId,
				Name:         instanceNameTag,
				Age:          time.Since(*instance.LaunchTime),
				PrivateDns:   *instance.PrivateDnsName,
				InstanceType: string(instance.InstanceType),
				Architecture: string(instance.Architecture),
			})
		}
	}

	return &instances, nil
}

func GetClusterNodes(clusterName string, region string) (*custom.GetClusterNodesResponse, error) {
	var instances []custom.Instance

	managedInstances, err := GetInstancesByTag(clusterName, "tag:eks:eks-cluster-name", region)
	if err != nil {
		return nil, err
	}

	karpenterInstances, err := GetInstancesByTag(clusterName, "tag:eks:cluster-name", region)
	if err != nil {
		return nil, err
	}

	instances = append(instances, *managedInstances...)
	instances = append(instances, *karpenterInstances...)

	response := custom.GetClusterNodesResponse{
		Instances: &instances,
	}

	return &response, nil
}

func TerminateInstances(ctx context.Context, instances *[]custom.Instance, region string) error {
	ec2Svc := SetupEc2Client(ctx, region, "")

	payload := ec2.TerminateInstancesInput{
		InstanceIds: []string{},
	}
	for _, instance := range *instances {
		payload.InstanceIds = append(payload.InstanceIds, instance.Id)
	}

	resp, err := ec2Svc.TerminateInstances(ctx, &payload)
	if err != nil {
		return err
	}

	var successCount int

	for _, instance := range resp.TerminatingInstances {
		if instance.CurrentState.Name == types.InstanceStateNameShuttingDown {
			successCount++
		}
	}

	if successCount != len(*instances) {
		return fmt.Errorf("%v of %v instances failed to terminate.", len(*instances)-successCount, len(*instances))
	}

	return nil
}

func getVpcName(tags []types.Tag) string {
	for _, tag := range tags {
		if *tag.Key == "Name" {
			return *tag.Value
		}
	}

	return ""
}

func GetVpcs(ctx context.Context, region string, profile string, accountName string) (*[]custom.VPC, error) {
	ec2Svc := SetupEc2Client(ctx, region, profile)

	response, err := ec2Svc.DescribeVpcs(ctx, &ec2.DescribeVpcsInput{})
	if err != nil {
		return nil, err
	}

	var vpcs []custom.VPC

	for _, vpc := range response.Vpcs {
		vpcs = append(vpcs, custom.VPC{
			AccountName: accountName,
			VpcName:     getVpcName(vpc.Tags),
			VpcId:       *vpc.VpcId,
			CidrBlock:   *vpc.CidrBlock,
		})
	}

	return &vpcs, nil
}
