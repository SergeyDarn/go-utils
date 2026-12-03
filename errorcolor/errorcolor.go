// Package errorcolor provides useful helper functions to handle errors
package errorcolor

import (
	"fmt"

	"github.com/SergeyDarn/go-utils/color"
)

func HandleQuick(err error) {
	if err != nil {
		Panic(err.Error())
	}
}

func Handle(err error, description string) {
	if err != nil {
		Panic(Prepare(err, description))
	}
}

func Handlef(err error, description string, args ...any) {
	Handle(err, fmt.Sprintf(description, args...))
}

func Panic(errStr string) {
	panic(color.Error(errStr))
}

func Panicf(errStr string, args ...any) {
	Panic(fmt.Sprintf(errStr, args...))
}

func Prepare(err error, description string) string {
	return fmt.Sprintf("%s: %s", description, err.Error())
}
