package sqlbuilder

import "strings"

// ColumnValue represents a single database column and its corresponding value
// to be used in SQL INSERT statements.
type ColumnValue struct {
	Column string
	Value  string
}

// BuildSelectQuery generates a valid SQL SELECT query for the specified table and columns.
// If the columns slice is empty or nil, it defaults to the wildcard "*".
func BuildSelectQuery(table string, columns []string) string {
	b := new(strings.Builder)
	b.Grow(128)

	b.WriteString("SELECT ")
	if len(columns) == 0 {
		b.WriteByte('*')
	} else {
		b.WriteString(columns[0])
		for i := 1; i < len(columns); i++ {
			b.WriteString(", ")
			b.WriteString(columns[i])
		}
	}

	b.WriteString(" FROM ")
	b.WriteString(table)
	b.WriteByte(';')

	return b.String()
}

// BuildBatchInserts generates a slice of individual SQL INSERT statements for the provided rows.
// Empty rows are skipped, and values must be enclosed in single quotes.
func BuildBatchInserts(table string, rows [][]ColumnValue) []string {
	result := make([]string, 0, len(rows))

	b := new(strings.Builder)
	for _, row := range rows {
		if len(row) == 0 {
			continue
		}

		b.Reset()
		b.Grow(128)
		b.WriteString("INSERT INTO ")
		b.WriteString(table)
		b.WriteString(" (")
		b.WriteString(row[0].Column)
		for i := 1; i < len(row); i++ {
			b.WriteString(", ")
			b.WriteString(row[i].Column)
		}
		b.WriteString(") VALUES ('")
		b.WriteString(row[0].Value)
		b.WriteByte('\'')
		for i := 1; i < len(row); i++ {
			b.WriteString(", '")
			b.WriteString(row[i].Value)
			b.WriteByte('\'')
		}

		b.WriteString(");")

		result = append(result, b.String())
	}

	return result
}
