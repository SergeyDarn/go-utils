// Package colorerror provides useful helper functions to handle errors
package colorerror

import (
	"fmt"

	"github.com/SergeyDarn/go-utils/color"
)

func Handle(err error) {
	if err != nil {
		Panic(err.Error())
	}
}

func HandleDesc(err error, description string) {
	if err != nil {
		Panic(Prepare(err, description))
	}
}

func HandleDescf(err error, description string, args ...any) {
	HandleDesc(err, fmt.Sprintf(description, args...))
}

func Panic(errStr string) {
	panic(color.Danger(errStr))
}

func Panicf(errStr string, args ...any) {
	Panic(fmt.Sprintf(errStr, args...))
}

func Prepare(err error, description string) string {
	return fmt.Sprintf("%s: %s", description, err.Error())
}
