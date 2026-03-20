package utils

import (
	"encoding/json"
	"fmt"
	"strconv"

	"charm.land/bubbles/v2/table"
	"charm.land/lipgloss/v2"
	"go.yaml.in/yaml/v2"
)

func printJson(d any) error {
	raw, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}

	fmt.Println(string(raw))
	return nil
}

func printYaml(d any) error {
	raw, err := yaml.Marshal(d)
	if err != nil {
		return err
	}

	fmt.Println(string(raw))
	return nil
}

func LogData(d any) error {
	switch FormatArg {
	case "text":
		if v, ok := d.(ITable); ok {
			LogTable(v)
			return nil
		}

		if v, ok := d.(string); ok {
			fmt.Println(v)
			return nil
		}

		if err := printJson(d); err != nil {
			return err
		}
	case "json":
		if err := printJson(d); err != nil {
			return err
		}
	case "yaml":
		if err := printYaml(d); err != nil {
			return err
		}
	}

	return nil
}

func getTableColumnWidths(columnNames []string, data [][]string, maxWidths []int) []int {
	columnWidths := make([]int, len(columnNames))

	for i, name := range columnNames {
		columnWidths[i] = min(len(name), maxWidths[i])
	}

	for _, row := range data {
		for colIndex, value := range row {
			if len(value) > columnWidths[colIndex] {
				columnWidths[colIndex] = min(len(value), maxWidths[colIndex])
			}
		}
	}

	return columnWidths
}

type ITable interface {
	ColumnNames() []string

	MaxColumnsWidths() []int

	Data() [][]string
}

func LogTable(t ITable) {
	columnNames := t.ColumnNames()
	data := t.Data()

	columnWidths := getTableColumnWidths(columnNames, data, t.MaxColumnsWidths())

	var rows []table.Row

	for idx, element := range data {
		rows = append(rows, append([]string{strconv.Itoa(idx + 1)}, element...))
	}

	columns := []table.Column{
		{Title: "", Width: 2}, // Number column
	}

	for idx, element := range columnNames {
		columns = append(columns, table.Column{
			Title: element,
			Width: columnWidths[idx],
		})
	}

	var tableWidth int
	for _, c := range columns {
		tableWidth += c.Width + 2
	}

	tModel := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithWidth(tableWidth),
		table.WithHeight(1+len(rows)),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderBottom(true).
		Bold(false)
	s.Selected = s.Selected.Foreground(lipgloss.NoColor{}).Bold(false)
	tModel.SetStyles(s)

	fmt.Println(lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).Render(tModel.View()))
}
