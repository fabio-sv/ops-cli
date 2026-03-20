package cluster

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"
)

type disconnectModel struct {
	spinner spinner.Model
	done    bool
	message string
	err     error
}

type disconnectDoneMsg struct{}

func disconnectInitialModel() disconnectModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#56d18b"))
	return disconnectModel{spinner: s, message: fmt.Sprintf("Ending process on port %v...", portArg)}
}

func (m disconnectModel) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		endProcessOnPort(portArg),
	)
}

func (m disconnectModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "q" {
			return m, tea.Quit
		}
	case error:
		m.done = true
		m.err = msg
		return m, tea.Quit // zero exit-code, TODO: change to exit code 1
	case disconnectDoneMsg:
		m.done = true
		return m, tea.Quit
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m disconnectModel) View() tea.View {
	if m.err != nil {
		return tea.NewView(fmt.Sprintf("There was an error disconnecting: %s.\n", m.err))
	}

	if m.done {
		return tea.NewView(fmt.Sprintf("✅ Ended SSM Session on port %v!\n", portArg))
	}

	return tea.NewView(fmt.Sprintf("%s %s\n", m.spinner.View(), m.message))
}

func endProcessOnPort(port int) tea.Cmd {
	return func() tea.Msg {
		time.Sleep(3 * time.Second)

		cmd := exec.Command("lsof", "-t", "-i", fmt.Sprintf(":%d", port))
		output, err := cmd.Output()
		if err != nil {
			return fmt.Errorf("no process found on port %d", port)
		}

		pid := strings.TrimSpace(string(output))
		if pid == "" {
			return fmt.Errorf("no process found on port %d", port)
		}

		pidInt, err := strconv.Atoi(pid)
		if err != nil {
			return fmt.Errorf("invalid PID: %s", pid)
		}

		process, err := os.FindProcess(pidInt)
		if err != nil {
			return fmt.Errorf("could not find process: %v", err)
		}

		if err := process.Signal(syscall.SIGTERM); err != nil {
			return fmt.Errorf("could not end the process: %v", err)
		}

		log.Printf("Successfully ended process %d on port %d\n", pidInt, port)
		return disconnectDoneMsg{}
	}
}

// disconnectCmd represents the disconnect command
var disconnectCmd = &cobra.Command{
	Use:   "disconnect",
	Short: "Disconnect SSM port forwarding session",
	Long:  ``,
	Run: func(cmd *cobra.Command, args []string) {
		p := tea.NewProgram(disconnectInitialModel())
		_, err := p.Run()

		if err != nil {
			log.Fatal(err)
		}
	},
}

func init() {
	ClusterCmd.AddCommand(disconnectCmd)
}
