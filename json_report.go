package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
)

func writeJSONReport(pages map[string]PageData, filename string) error {
	if len(pages) == 0 {
		return errors.New("no data to write to JSON")
	}

	// sort map keys for deterministic output
	keys := make([]string, 0, len(pages))
	for key := range pages {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	// build a []PageData in sorted order
	sortedPageData := make([]PageData, 0, len(pages))
	for _, key := range keys {
		sortedPageData = append(sortedPageData, pages[key])
	}

	// marshal it with json.MarshalIndent using indent=2
	data, err := json.MarshalIndent(sortedPageData, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshaling json: %v", err)
	}

	// write the result to disk with os.WriteFile
	if err := os.WriteFile("report.json", data, 0o644); err != nil {
		return fmt.Errorf("error writing to file: %v", err)
	}

	fmt.Printf("Report written to %s\n", filename)
	return nil
}
