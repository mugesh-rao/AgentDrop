package merge

import (
	"encoding/csv"
	"encoding/json"
	"reflect"
	"slices"
	"strings"
)

type tableRow struct {
	fields []string
	object map[string]any
	raw    string
}

type table struct {
	columns []string
	rows    []tableRow
}

type keyedTable struct {
	order []any
	rows  map[any]*tableRow
}

// MergeTabular merges CSV, TSV or JSONL rows using keyCol. An empty keyCol
// selects an ID-like column or the first column. On a row conflict it keeps
// the ours version of that row, including deletions, and merges the other rows.
// Invalid input or incompatible delimited headers return ours with a conflict.
func MergeTabular(format string, base, ours, theirs string, keyCol string) (merged string, conflict bool) {
	var delimiter rune
	switch strings.TrimPrefix(strings.ToLower(strings.TrimSpace(format)), ".") {
	case "csv":
		delimiter = ','
	case "tsv":
		delimiter = '\t'
	case "jsonl":
	default:
		return ours, true
	}

	var tables [3]table
	var columns []string
	for i, input := range [...]string{base, ours, theirs} {
		var valid bool
		if delimiter == 0 {
			tables[i], valid = readJSONLines(input)
		} else {
			tables[i], valid = readDelimited(input, delimiter)
		}
		if !valid {
			return ours, true
		}
		if len(columns) == 0 {
			columns = tables[i].columns
		}
	}
	if len(columns) == 0 {
		// Empty JSON objects have no usable key.
		return ours, len(tables[0].rows)+len(tables[1].rows)+len(tables[2].rows) > 0
	}

	keyIndex := keyColumn(columns, keyCol)
	if keyIndex < 0 {
		return ours, true
	}
	var indexed [3]keyedTable
	for i, input := range tables {
		if delimiter != 0 && len(input.columns) != 0 && !slices.Equal(input.columns, columns) {
			return ours, true
		}
		var valid bool
		indexed[i], valid = indexRows(input.rows, keyIndex, columns[keyIndex], delimiter == 0)
		if !valid {
			return ours, true
		}
	}

	switch {
	case ours == theirs || theirs == base:
		return ours, false
	case ours == base:
		return theirs, false
	}

	rows, conflict := mergeRows(indexed)
	return writeRows(rows, columns, delimiter), conflict
}

func readDelimited(input string, delimiter rune) (table, bool) {
	reader := csv.NewReader(strings.NewReader(input))
	reader.Comma = delimiter
	records, err := reader.ReadAll()
	if err != nil || len(records) == 0 {
		return table{}, err == nil
	}
	columns := records[0]
	seen := make(map[string]bool, len(columns))
	for _, column := range columns {
		if seen[column] {
			return table{}, false
		}
		seen[column] = true
	}
	rows := make([]tableRow, 0, len(records)-1)
	for _, record := range records[1:] {
		rows = append(rows, tableRow{fields: record})
	}
	return table{columns: columns, rows: rows}, true
}

func readJSONLines(input string) (table, bool) {
	var result table
	for _, line := range strings.Split(input, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		columns, object, valid := readJSONObject(line)
		if !valid {
			return table{}, false
		}
		if len(result.rows) == 0 {
			result.columns = columns
		}
		result.rows = append(result.rows, tableRow{object: object, raw: line})
	}
	return result, true
}

// Keep field order so the first JSON property can serve as the fallback key.
func readJSONObject(line string) ([]string, map[string]any, bool) {
	decoder := json.NewDecoder(strings.NewReader(line))
	decoder.UseNumber()
	start, err := decoder.Token()
	if err != nil || start != json.Delim('{') {
		return nil, nil, false
	}

	var columns []string
	object := make(map[string]any)
	for decoder.More() {
		token, err := decoder.Token()
		name, isString := token.(string)
		if err != nil || !isString {
			return nil, nil, false
		}
		if _, exists := object[name]; exists {
			return nil, nil, false
		}
		var value any
		if err := decoder.Decode(&value); err != nil {
			return nil, nil, false
		}
		object[name] = value
		columns = append(columns, name)
	}
	if _, err := decoder.Token(); err != nil || decoder.InputOffset() != int64(len(line)) {
		return nil, nil, false
	}
	return columns, object, true
}

func keyColumn(columns []string, requested string) int {
	find := func(name string) int {
		for i, column := range columns {
			if strings.EqualFold(strings.TrimSpace(column), name) {
				return i
			}
		}
		return -1
	}

	if requested != "" {
		if index := slices.Index(columns, requested); index >= 0 {
			return index
		}
		return find(strings.TrimSpace(requested))
	}
	for _, candidate := range [...]string{"id", "key", "sku", "uuid"} {
		if index := find(candidate); index >= 0 {
			return index
		}
	}
	for i, column := range columns {
		name := strings.ToLower(strings.TrimSpace(column))
		if strings.HasSuffix(name, "_id") || strings.HasSuffix(name, "-id") || strings.HasSuffix(name, " id") {
			return i
		}
	}
	if index := find("name"); index >= 0 {
		return index
	}
	return 0
}

func indexRows(rows []tableRow, keyIndex int, keyName string, jsonLines bool) (keyedTable, bool) {
	indexed := keyedTable{order: make([]any, 0, len(rows)), rows: make(map[any]*tableRow, len(rows))}
	for i := range rows {
		row := &rows[i]
		var key any
		if jsonLines {
			key = row.object[keyName]
		} else {
			key = row.fields[keyIndex]
		}
		switch key {
		case nil, "":
			return keyedTable{}, false
		}
		// JSON scalar keys preserve their types and exact number values.
		switch key.(type) {
		case string, json.Number, bool:
		default:
			return keyedTable{}, false
		}
		if _, exists := indexed.rows[key]; exists {
			return keyedTable{}, false
		}
		indexed.rows[key] = row
		indexed.order = append(indexed.order, key)
	}
	return indexed, true
}

func mergeRows(tables [3]keyedTable) ([]*tableRow, bool) {
	base, ours, theirs := tables[0], tables[1], tables[2]
	seen := make(map[any]bool)
	var rows []*tableRow
	conflict := false
	for _, input := range tables {
		for _, key := range input.order {
			if seen[key] {
				continue
			}
			seen[key] = true
			baseRow, ourRow, theirRow := base.rows[key], ours.rows[key], theirs.rows[key]
			switch {
			case sameRow(ourRow, theirRow), sameRow(theirRow, baseRow):
			case sameRow(ourRow, baseRow):
				ourRow = theirRow
			default:
				conflict = true
			}
			if ourRow != nil {
				rows = append(rows, ourRow)
			}
		}
	}
	return rows, conflict
}

func sameRow(a, b *tableRow) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.object != nil {
		return reflect.DeepEqual(a.object, b.object)
	}
	return slices.Equal(a.fields, b.fields)
}

func writeRows(rows []*tableRow, columns []string, delimiter rune) string {
	var output strings.Builder
	if delimiter == 0 {
		for _, row := range rows {
			output.WriteString(row.raw)
			output.WriteByte('\n')
		}
	} else {
		records := make([][]string, 0, len(rows)+1)
		records = append(records, columns)
		for _, row := range rows {
			records = append(records, row.fields)
		}
		writer := csv.NewWriter(&output)
		writer.Comma = delimiter
		// The fixed delimiter and strings.Builder make writes infallible.
		_ = writer.WriteAll(records)
	}
	return output.String()
}
