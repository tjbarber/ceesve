package main

import (
	"encoding/csv"
	"os"
)

type Document struct {
	columns  []string
	rows     [][]string
	rowCount int
	fileName string
}

func LoadDocument(filePath string) (Document, error) {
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
		columns:  records[0],
		rows:     records[1:],
		rowCount: len(records),
		fileName: filePath,
	}

	return document, nil
}
