package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"
)

func processFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// Skip header
	_, err = reader.Read()
	if err != nil {
		return err
	}

	var firstTS, lastTS int64
	firstRecord := true
	rows := 0

	for {
		record, err := reader.Read()

		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		ts, err := strconv.ParseInt(record[0], 10, 64)
		if err != nil {
			continue
		}

		if firstRecord {
			firstTS = ts
			firstRecord = false
		}

		lastTS = ts
		rows++
	}

	fmt.Printf("\n=== %s ===\n", filename)
	fmt.Printf("Rows: %d\n", rows)
	fmt.Printf("First: %s\n", time.UnixMilli(firstTS).UTC().Format(time.RFC3339))
	fmt.Printf("Last : %s\n", time.UnixMilli(lastTS).UTC().Format(time.RFC3339))

	return nil
}

func main() {
	files := []string{
		"data/1H.csv",
		"data/4H.csv",
	}

	for _, file := range files {
		if err := processFile(file); err != nil {
			fmt.Printf("Error processing %s: %v\n", file, err)
		}
	}
}
