package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: align-tables <folder>")
		os.Exit(1)
	}

	folder := os.Args[1]
	processed := 0
	changed := 0

	err := filepath.Walk(folder, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasSuffix(strings.ToLower(path), ".md") {
			processed++
			if processFile(path) {
				changed++
				fmt.Printf("Aligned: %s\n", path)
			}
		}
		return nil
	})

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\nProcessed %d files, changed %d files\n", processed, changed)
}

func processFile(path string) bool {
	content, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading %s: %v\n", path, err)
		return false
	}

	lines := strings.Split(string(content), "\n")
	newLines, changed := alignTables(lines)

	if !changed {
		return false
	}

	err = os.WriteFile(path, []byte(strings.Join(newLines, "\n")), 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing %s: %v\n", path, err)
		return false
	}

	return true
}

func alignTables(lines []string) ([]string, bool) {
	result := make([]string, 0, len(lines))
	changed := false
	i := 0

	tableRowRegex := regexp.MustCompile(`^\s*\|.*\|\s*$`)
	separatorRegex := regexp.MustCompile(`^\s*\|[\s\-:|]+\|\s*$`)

	for i < len(lines) {
		// Check if this is the start of a table
		if tableRowRegex.MatchString(lines[i]) {
			tableStart := i
			tableEnd := i

			// Find the end of the table
			for tableEnd < len(lines) && tableRowRegex.MatchString(lines[tableEnd]) {
				tableEnd++
			}

			// Process the table
			tableLines := lines[tableStart:tableEnd]
			if len(tableLines) >= 2 && separatorRegex.MatchString(tableLines[1]) {
				alignedTable, tableChanged := alignTable(tableLines)
				result = append(result, alignedTable...)
				if tableChanged {
					changed = true
				}
			} else {
				result = append(result, tableLines...)
			}
			i = tableEnd
		} else {
			result = append(result, lines[i])
			i++
		}
	}

	return result, changed
}

func alignTable(tableLines []string) ([]string, bool) {
	if len(tableLines) < 2 {
		return tableLines, false
	}

	// Parse all rows into cells
	rows := make([][]string, len(tableLines))
	maxCols := 0

	for i, line := range tableLines {
		cells := parseCells(line)
		rows[i] = cells
		if len(cells) > maxCols {
			maxCols = len(cells)
		}
	}

	// Find max width for each column
	colWidths := make([]int, maxCols)
	for _, row := range rows {
		for j, cell := range row {
			width := utf8.RuneCountInString(cell)
			if width > colWidths[j] {
				colWidths[j] = width
			}
		}
	}

	// Rebuild the table with aligned columns
	result := make([]string, len(tableLines))
	changed := false

	for i, row := range rows {
		var sb strings.Builder
		sb.WriteString("|")

		isSeparator := i == 1 && isSeparatorRow(tableLines[i])

		for j := 0; j < maxCols; j++ {
			var cell string
			if j < len(row) {
				cell = row[j]
			}

			if isSeparator {
				// For separator row, use dashes
				sb.WriteString(" ")
				sb.WriteString(strings.Repeat("-", colWidths[j]))
				sb.WriteString(" |")
			} else {
				// For regular rows, pad with spaces
				sb.WriteString(" ")
				sb.WriteString(cell)
				padding := colWidths[j] - utf8.RuneCountInString(cell)
				sb.WriteString(strings.Repeat(" ", padding))
				sb.WriteString(" |")
			}
		}

		result[i] = sb.String()
		if result[i] != tableLines[i] {
			changed = true
		}
	}

	return result, changed
}

func parseCells(line string) []string {
	// Remove leading/trailing pipes and split
	line = strings.TrimSpace(line)
	if strings.HasPrefix(line, "|") {
		line = line[1:]
	}
	if strings.HasSuffix(line, "|") {
		line = line[:len(line)-1]
	}

	parts := strings.Split(line, "|")
	cells := make([]string, len(parts))
	for i, p := range parts {
		cells[i] = strings.TrimSpace(p)
	}
	return cells
}

func isSeparatorRow(line string) bool {
	line = strings.TrimSpace(line)
	// Check if this row only contains |, -, :, and spaces
	for _, r := range line {
		if r != '|' && r != '-' && r != ':' && r != ' ' {
			return false
		}
	}
	return strings.Contains(line, "-")
}
