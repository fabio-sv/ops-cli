package cluster

import (
	"context"
	"fmt"
	"log"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"

	"github.com/fabio-sv/ops-cli/utils"
)

type ConnectDoneMsg struct {
	AccountId   string
	AccountName string
}

type connectModel struct {
	ctx         context.Context
	spinner     spinner.Model
	done        bool
	message     string
	err         error
	accountId   string
	accountName string
}

func connectInitialModel(ctx context.Context) connectModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#56d18b"))

	return connectModel{
		ctx:     ctx,
		spinner: s,
		message: fmt.Sprintf("Connecting to %s cluster on port %v...", nameArg, portArg),
	}
}

func (m connectModel) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		utils.ConnectToCluster(m.ctx, utils.RegionArg, nameArg, portArg),
	)
}

func (m connectModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "c" {
			return m, tea.Quit
		}
	case error:
		m.err = msg
		m.done = true

		return m, tea.Quit // TODO: change to exit code 1
	case utils.AccountDetails:
		m.done = true
		m.accountId = msg.AccountId
		m.accountName = msg.AccountName

		return m, tea.Quit
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)

		return m, cmd
	}
	return m, nil
}

func (m connectModel) View() tea.View {
	if m.err != nil {
		return tea.NewView(fmt.Sprintf("There was an error connecting: %s.\n", m.err))
	}

	if m.done {
		return tea.NewView(fmt.Sprintf("✅ Connected to %s cluster! [%s (%s)]\nRun `kubectl get svc -n platform` to try it out.\n", nameArg, m.accountName, m.accountId))
	}

	return tea.NewView(fmt.Sprintf("%s %s\n", m.spinner.View(), m.message))
}

// connectCmd represents the connect command
var connectCmd = &cobra.Command{
	Use:   "connect",
	Short: "Connect using SSM Port Forwarding over a Bastion host",
	Long:  ``,
	Run: func(cmd *cobra.Command, args []string) {
		p := tea.NewProgram(connectInitialModel(cmd.Context()))
		_, err := p.Run()

		if err != nil {
			log.Fatal(err)
		}
	},
}

func init() {
	ClusterCmd.AddCommand(connectCmd)
}
