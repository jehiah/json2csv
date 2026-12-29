package main

import (
	"bytes"
	"encoding/csv"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestArrayFieldPreservesItemBoundaries(t *testing.T) {
	input := bytes.NewBufferString(`{"subject_places":["United States","China"],"subjects":["a,b","quoted \"word\""],"empty":[]}`)
	var output bytes.Buffer
	json2csv(input, csv.NewWriter(&output), []string{"subject_places", "subjects", "empty"}, false)

	row, err := csv.NewReader(&output).Read()
	require.NoError(t, err)
	require.Equal(t, []string{`["United States","China"]`, `["a,b","quoted \"word\""]`, `[]`}, row)
}
