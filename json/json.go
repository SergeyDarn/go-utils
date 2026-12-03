// Package json provides helpers for working with json
package json

import (
	"encoding/json"
	"os"

	errorc "github.com/SergeyDarn/go-utils/colorerror"
)

func Read[T any](file string) T {
	jsonStr, fileErr := os.ReadFile(file)
	errorc.HandleDesc(fileErr, "error when opening json file")

	var parsedJSON T
	jsonErr := json.Unmarshal(jsonStr, &parsedJSON)
	errorc.HandleDesc(jsonErr, "error when parsing json file")

	return parsedJSON
}
