package document

import (
	"encoding/csv"
	"os"
)

type Document struct {
	Columns  []string
	Rows     [][]string
	RowCount int
	FileName string
}

func Load(filePath string) (Document, error) {
	f, err := os.Open(filePath)

	if err != nil {
		return Document{}, err
	}

	csvReader := csv.NewReader(f)
	records, err := csvReader.ReadAll()

	if err != nil {
		return Document{}, err
	}

	// TODO: We need to do some detection to see if the first row is headers
	// or not. For now we're just going to use the first row as headers and the
	// rest as the rows

	// We should also do some checks if the file is empty

	document := Document{
		Columns:  records[0],
		Rows:     records[1:],
		RowCount: len(records),
		FileName: filePath,
	}

	return document, nil
}
