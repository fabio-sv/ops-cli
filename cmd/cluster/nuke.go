package cluster

import (
	"context"
	"fmt"
	"log"
	"strconv"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"

	"github.com/fabio-sv/ops-cli/utils"
)

var baseStyle = lipgloss.NewStyle().
	BorderStyle(lipgloss.NormalBorder())

type nukeModel struct {
	err       error
	spinner   spinner.Model
	table     table.Model
	textInput textinput.Model

	capturing bool
	done      bool

	accountInfo *utils.AccountInfo
	clusterInfo *utils.ClusterInfo
	ec2Info     *utils.Ec2Info
}

func setupTable(ec2Info *utils.Ec2Info) table.Model {
	columns := []table.Column{
		{Title: "", Width: 2},
		{Title: "ID", Width: 19},
		{Title: "NAME", Width: 20},
		{Title: "KUBE NODE", Width: 44},
		{Title: "INSTANCE TYPE", Width: 20},
		{Title: "ARCH", Width: 8},
		{Title: "AGE", Width: 4},
	}

	var columnsLength int
	for _, c := range columns {
		columnsLength += c.Width + 2
	}

	var rows []table.Row

	for idx, ec2 := range ec2Info.Instances {
		rows = append(rows, []string{
			strconv.Itoa(1 + idx),
			ec2.Id,
			ec2.Name,
			ec2.PrivateDns,
			ec2.InstanceType,
			ec2.Architecture,
			fmt.Sprintf("%sh", strconv.FormatFloat(ec2.Age.Abs().Hours(), 'f', 0, 64)),
		})
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithWidth(columnsLength),
		table.WithHeight(1+len(rows)),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderBottom(true).
		Bold(false)
	s.Selected = s.Selected.Foreground(lipgloss.NoColor{}).Bold(false)
	t.SetStyles(s)

	return t
}

func nukeInitialModel() nukeModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#56d18b"))

	ti := textinput.New()
	ti.Placeholder = "terminate/exit"
	ti.SetVirtualCursor(false)
	ti.Focus()
	ti.CharLimit = 156
	ti.SetWidth(20)

	return nukeModel{
		spinner:   s,
		textInput: ti,
	}
}

func (m nukeModel) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, getAccountDetailsCmd)
}

func (m nukeModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "enter":
			m.capturing = false

			if m.textInput.Value() == "terminate" {
				return m, m.nukeNodes
			}

			if m.textInput.Value() == "exit" {
				return m, tea.Quit
			}

			return m, tea.Quit
		case "ctrl+c", "q", "esc":
			m.capturing = true
			return m, tea.Quit
		}
	case error:
		m.err = msg
		return m, tea.Quit
	case utils.AccountInfo:
		m.accountInfo = &msg
		return m, getClusterDetailsCmd
	case utils.ClusterInfo:
		m.clusterInfo = &msg
		return m, getEc2DetailsCmd
	case utils.Ec2Info:
		m.ec2Info = &msg
		m.table = setupTable(&msg)
		m.capturing = true
		return m, textinput.Blink
	case NukedNodesMsg:
		m.done = true
		return m, tea.Quit
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}

	var cmd tea.Cmd
	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

func (m nukeModel) View() tea.View {
	var s string

	if m.err != nil {
		return tea.NewView(fmt.Sprintf("There was an error: %s", m.err.Error()))
	}

	if m.accountInfo == nil {
		return tea.NewView(fmt.Sprintf("%s Fetching Account information...", m.spinner.View()))
	}

	s += fmt.Sprintf("AWS Account %s (%s)\n", m.accountInfo.Name, m.accountInfo.Id)

	if m.clusterInfo == nil {
		return tea.NewView(fmt.Sprintf("%s%s Fetching Cluster information in %s (%s)...", s, m.spinner.View(), m.accountInfo.Name, m.accountInfo.Id))
	}

	s += fmt.Sprintf("EKS Cluster %s (%s)\n", nameArg, m.clusterInfo.Endpoint)

	if m.ec2Info == nil {
		return tea.NewView(fmt.Sprintf("%s%s Fetching EC2 information...", s, m.spinner.View()))
	}

	s += baseStyle.Render(m.table.View()) + "\n"

	if m.capturing {
		var c *tea.Cursor
		if !m.textInput.VirtualCursor() {
			c = m.textInput.Cursor()
			c.Y += lipgloss.Height(s)
		}

		str := lipgloss.JoinVertical(lipgloss.Top, s, m.textInput.View(), "\n(ctrl+c to quit)")
		if m.capturing {
			str += "\n"
		}

		v := tea.NewView(str)
		v.Cursor = c
		return v
	}

	if !m.done {
		s += fmt.Sprintf("\n%s\n%s Nuking nodes...", m.textInput.View(), m.spinner.View())
		return tea.NewView(s)
	}

	s += fmt.Sprintf("\n%s\nNuking nodes... Completed. %v of %v nodes terminated.\n", m.textInput.View(), len(m.table.Rows()), len(m.table.Rows()))
	return tea.NewView(s)
}

type NukedNodesMsg struct{}

func (m nukeModel) nukeNodes() tea.Msg {
	if err := utils.TerminateInstances(context.Background(), &m.ec2Info.Instances, utils.RegionArg); err != nil {
		return err
	}

	return NukedNodesMsg{}
}

func getAccountDetailsCmd() tea.Msg {
	stsSvc := utils.SetupStsClient(context.Background(), utils.RegionArg, "")
	iamSvc := utils.SetupIamClient(context.Background(), utils.RegionArg, "")

	accountId, accountName, err := utils.GetAccountDetails(context.Background(), stsSvc, iamSvc)
	if err != nil {
		return err
	}

	return utils.AccountInfo{
		Id:   *accountId,
		Name: *accountName,
	}
}

func getClusterDetailsCmd() tea.Msg {
	eksSvc := utils.SetupEksClient(context.Background(), utils.RegionArg)

	endpoint, err := utils.GetClusterEndpoint(context.Background(), eksSvc, nameArg)
	if err != nil {
		return err
	}

	return utils.ClusterInfo{
		Endpoint: *endpoint,
	}
}

func getEc2DetailsCmd() tea.Msg {
	resp, err := utils.GetClusterNodes(nameArg, utils.RegionArg)
	if err != nil {
		return err
	}

	return utils.Ec2Info{
		Instances: *resp.Instances,
	}
}

var nukeCmd = &cobra.Command{
	Use:   "nuke",
	Short: "Deletes all nodes attached to the cluster",
	Run: func(cmd *cobra.Command, args []string) {
		p := tea.NewProgram(nukeInitialModel(), tea.WithContext(cmd.Context()))
		_, err := p.Run()

		if err != nil {
			log.Fatal(err)
		}
	},
}

func init() {
	ClusterCmd.AddCommand(nukeCmd)
}
