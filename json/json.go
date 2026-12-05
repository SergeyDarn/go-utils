// Package json provides helpers for working with json
package json

import (
	"encoding/json"
	"fmt"
	"os"
)

func Read[T any](file string) (*T, error) {
	jsonStr, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("error when opening json file %q", file)
	}

	var parsedJSON T
	err = json.Unmarshal(jsonStr, &parsedJSON)
	if err != nil {
		return nil, fmt.Errorf("error when parsing json file %q", file)
	}

	return &parsedJSON, nil
}
