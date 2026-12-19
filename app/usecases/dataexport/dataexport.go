// Package dataexport writes a player's data into a zip archive.
package dataexport

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"

	"github.com/jmoiron/sqlx"
)

//go:embed README.txt
var readme string

// Write writes everything we have about a player and may hand out. README.txt
// tells them what is missing, so it has to change together with the files.
func Write(ctx context.Context, db *sqlx.DB, out io.Writer, userID int) error {
	archive := zip.NewWriter(out)

	file, err := archive.Create("README.txt")
	if err != nil {
		return err
	}
	if _, err := io.WriteString(file, readme); err != nil {
		return err
	}

	for _, table := range tables {
		file, err := archive.Create(table.file)
		if err != nil {
			return err
		}
		if err := writeRows(ctx, db, file, table.query, userID); err != nil {
			return fmt.Errorf("writing %s: %w", table.file, err)
		}
	}

	return archive.Close()
}

// writeRows writes the rows as a JSON array, one at a time, because some players
// have hundreds of thousands of scores.
func writeRows(ctx context.Context, db *sqlx.DB, out io.Writer, query string, userID int) error {
	rows, err := db.NamedQueryContext(ctx, query, map[string]interface{}{"user_id": userID})
	if err != nil {
		return err
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return err
	}

	buffered := bufio.NewWriter(out)
	separator := "[\n"
	for rows.Next() {
		values, err := rows.SliceScan()
		if err != nil {
			return err
		}
		row, err := encodeRow(columns, values)
		if err != nil {
			return err
		}
		buffered.WriteString(separator)
		buffered.Write(row)
		separator = ",\n"
	}
	if err := rows.Err(); err != nil {
		return err
	}

	if separator == "[\n" {
		buffered.WriteString("[")
	}
	buffered.WriteString("\n]\n")
	return buffered.Flush()
}

// encodeRow keeps the order of the columns, which encoding a map would not.
func encodeRow(columns []string, values []interface{}) ([]byte, error) {
	row := []byte("{")
	for i, column := range columns {
		value := values[i]
		if text, ok := value.([]byte); ok {
			value = string(text)
		}
		encodedName, err := encode(column)
		if err != nil {
			return nil, err
		}
		encodedValue, err := encode(value)
		if err != nil {
			return nil, err
		}
		if i > 0 {
			row = append(row, ", "...)
		}
		row = append(row, encodedName...)
		row = append(row, ": "...)
		row = append(row, encodedValue...)
	}
	return append(row, '}'), nil
}

// encode leaves characters such as < readable, which json.Marshal would escape.
func encode(value interface{}) ([]byte, error) {
	var encoded bytes.Buffer
	encoder := json.NewEncoder(&encoded)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(encoded.Bytes(), []byte("\n")), nil
}
