package sqlbuilder

import (
	"fmt"
	"strings"
)

// ColumnValue represents a single database column and its corresponding value
// to be used in SQL INSERT statements.
type ColumnValue struct {
	Column string
	Value  string
}

// BuildSelectQuery generates a valid SQL SELECT query for the specified table and columns.
// If the columns slice is empty or nil, it defaults to the wildcard "*".
func BuildSelectQuery(table string, columns []string) string {
	builder := strings.Builder{}
	builder.WriteString("SELECT ")

	if len(columns) == 0 {
		builder.WriteString("*")
	} else {
		builder.WriteString(strings.Join(columns, ", "))
	}

	builder.WriteString(" FROM ")
	builder.WriteString(table)
	builder.WriteString(";")
	return builder.String()
}

// BuildBatchInserts generates a slice of individual SQL INSERT statements for the provided rows.
// Empty rows are skipped, and values must be enclosed in single quotes.
func BuildBatchInserts(table string, rows [][]ColumnValue) []string {
	result := make([]string, 0, len(rows))

	for _, row := range rows {
		builder := strings.Builder{}
		builder.WriteString("INSERT INTO ")
		builder.WriteString(table)

		cNames := make([]string, 0, len(row))
		cValues := make([]string, 0, len(row))

		for _, c := range row {
			cNames = append(cNames, c.Column)
			cValues = append(cValues, fmt.Sprintf("'%s'", c.Value))
		}

		builder.WriteString(fmt.Sprintf(" (%s)", strings.Join(cNames, ", ")))
		builder.WriteString(" VALUES ")
		builder.WriteString(
			fmt.Sprintf(
				"(%s)",
				strings.Join(cValues, ", "),
			),
		)

		builder.WriteString(";")
		result = append(result, builder.String())
	}

	return result
}