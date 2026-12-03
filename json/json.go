// Package json provides helpers for working with json
package json

import (
	"encoding/json"
	"os"

	errorc "github.com/SergeyDarn/go-utils/errorcolor"
)

func Read[T any](file string) T {
	jsonStr, fileErr := os.ReadFile(file)
	errorc.Handle(fileErr, "error when opening json file")

	var parsedJSON T
	jsonErr := json.Unmarshal(jsonStr, &parsedJSON)
	errorc.Handle(jsonErr, "error when parsing json file")

	return parsedJSON
}
