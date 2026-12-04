// Package json provides helpers for working with json
package json

import (
	"encoding/json"
	"os"

	errc "github.com/SergeyDarn/go-utils/errorcolor"
)

func Read[T any](file string) T {
	jsonStr, fileErr := os.ReadFile(file)
	errc.Handlef(fileErr, "error when opening json file %q", file)

	var parsedJSON T
	jsonErr := json.Unmarshal(jsonStr, &parsedJSON)
	errc.Handlef(jsonErr, "error when parsing json file %q", file)

	return parsedJSON
}
