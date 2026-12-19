package dataexport

import (
	"regexp"
	"slices"
	"testing"
	"time"
)

func TestReadmeListsEveryFile(t *testing.T) {
	var listed, written []string
	for _, match := range regexp.MustCompile(`(?m)^(\w+\.json) `).FindAllStringSubmatch(readme, -1) {
		listed = append(listed, match[1])
	}
	for _, table := range tables {
		written = append(written, table.file)
	}
	slices.Sort(listed)
	slices.Sort(written)
	if !slices.Equal(listed, written) {
		t.Errorf("README.txt lists %v, but the archive has %v", listed, written)
	}
}

func TestEncodeRow(t *testing.T) {
	row, err := encodeRow(
		[]string{"username", "clan", "id", "played_at"},
		[]interface{}{[]byte(`a "quoted" <ü>`), nil, int64(7), time.Unix(0, 0).UTC()},
	)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"username": "a \"quoted\" <ü>", "clan": null, "id": 7, "played_at": "1970-01-01T00:00:00Z"}`
	if string(row) != want {
		t.Errorf("got %s, want %s", row, want)
	}
}
