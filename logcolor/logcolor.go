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

func ErrorQuick(text string) {
	log.Error(color.Error(text))
}

func ErrorQuickf(text string, args ...any) {
	ErrorQuick(fmt.Sprintf(text, args...))
}

func Error(err error, description string) {
	ErrorQuick(errorc.Prepare(err, description))
}

func Errorf(err error, description string, args ...any) {
	Error(err, fmt.Sprintf(description, args...))
}
