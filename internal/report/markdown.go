package report

import (
	"fmt"
	"strings"
)

func (d Document) Markdown() ([]byte, error) {
	var b strings.Builder

	fmt.Fprintf(&b, "# Event Reliability Report\n\n")
	fmt.Fprintf(&b, "- **Report version:** %s\n", d.Version)
	fmt.Fprintf(&b, "- **Run ID:** `%s`\n", d.RunID)
	fmt.Fprintf(&b, "- **Status:** **%s**\n", d.Status)
	fmt.Fprintf(&b, "- **Evidence digest:** `%s`\n\n", d.EvidenceDigest)

	b.WriteString("## Scenarios\n\n")
	b.WriteString("| ID | Status | Planned | Materialized | Started | Completed | Interrupted | Skipped | Unmaterialized |\n")
	b.WriteString("|---|---|---:|---:|---:|---:|---:|---:|---:|\n")

	for _, item := range d.Scenarios {
		fmt.Fprintf(
			&b,
			"| %s | %s | %d | %d | %d | %d | %d | %d | %d |\n",
			markdownCell(string(item.ID)),
			item.Status,
			item.PlannedAttempts,
			item.MaterializedAttempts,
			item.StartedAttempts,
			item.CompletedAttempts,
			item.InterruptedAttempts,
			item.SkippedAttempts,
			item.UnmaterializedAttempts,
		)
	}

	b.WriteString("\n## Invariants\n\n")
	if len(d.Invariants) == 0 {
		b.WriteString("No invariant evaluation results were recorded.\n")
	} else {
		b.WriteString("| ID | Status | Path | Operator | Expected | Actual | Diagnostic |\n")
		b.WriteString("|---|---|---|---|---|---|---|\n")

		for _, item := range d.Invariants {
			expected := string(item.Expected)
			if expected == "" {
				expected = "—"
			}
			actual := string(item.Actual)
			if actual == "" {
				actual = "—"
			}

			fmt.Fprintf(
				&b,
				"| %s | %s | %s | %s | %s | %s | %s |\n",
				markdownCell(string(item.ID)),
				item.Status,
				markdownCell(item.Path),
				item.Operator,
				markdownCell(expected),
				markdownCell(actual),
				markdownCell(item.Diagnostic),
			)
		}
	}

	b.WriteString("\n## Evidence\n\n")
	b.WriteString("The complete canonical evidence document is included in the JSON report.\n")

	return []byte(b.String()), nil
}

func markdownCell(value string) string {
	value = strings.ReplaceAll(value, "|", "\\|")
	value = strings.ReplaceAll(value, "\r", " ")
	value = strings.ReplaceAll(value, "\n", " ")
	return value
}
