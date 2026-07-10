package output

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// printYAML outputs data as YAML.
func (p *outputImpl) printYAML(data any) error {
	out, err := yaml.Marshal(data)
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(out)
	return err
}

// printJSONCompact outputs data as compact JSON (no indentation), one value.
func (p *outputImpl) printJSONCompact(data any) error {
	encoder := json.NewEncoder(os.Stdout)
	return encoder.Encode(data)
}

// printCSV outputs a table of headers + rows as comma-separated values.
func (p *outputImpl) printCSV(headers []string, rows [][]string) error {
	w := csv.NewWriter(os.Stdout)
	if err := w.Write(headers); err != nil {
		return err
	}
	for _, row := range rows {
		if err := w.Write(row); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

// printMarkdown outputs a table of headers + rows as a Markdown table.
func (p *outputImpl) printMarkdown(headers []string, rows [][]string) error {
	var b strings.Builder
	b.WriteString("| " + strings.Join(headers, " | ") + " |\n")
	sep := make([]string, len(headers))
	for i := range sep {
		sep[i] = "---"
	}
	b.WriteString("| " + strings.Join(sep, " | ") + " |\n")
	for _, row := range rows {
		b.WriteString("| " + strings.Join(row, " | ") + " |\n")
	}
	//nolint:forbidigo // markdown table output requires fmt.Print
	_, err := fmt.Print(b.String())
	return err
}
