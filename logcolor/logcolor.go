// Package logcolor provides helpers for colorful logging
//
// Depends on charm/lipgloss and charm/log
package logcolor

import (
	"fmt"

	"charm.land/log/v2"
	"github.com/SergeyDarn/go-utils/color"
	errorc "github.com/SergeyDarn/go-utils/errorcolor"
)

func Success(text string) {
	log.Info(color.Success(text))
}

func Successf(text string, args ...any) {
	Success(fmt.Sprintf(text, args...))
}

func Warn(text string) {
	log.Warn(color.Warn(text))
}

func Warnf(text string, args ...any) {
	Warn(fmt.Sprintf(text, args...))
}

func Error(text string) {
	log.Error(color.Error(text))
}

func Errorf(text string, args ...any) {
	Error(fmt.Sprintf(text, args...))
}

func ErrorDesc(err error, description string) {
	Error(errorc.Prepare(err, description))
}

func ErrorDescf(err error, description string, args ...any) {
	ErrorDesc(err, fmt.Sprintf(description, args...))
}
