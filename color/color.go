// Package color provides helper function for coloring.
//
// Depends on charm/lipgloss
package color

import (
	"fmt"
	"image/color"

	"charm.land/lipgloss/v2"
)

var (
	green  = lipgloss.Color("#a6e3a1")
	yellow = lipgloss.Color("#f9e2af")
	red    = lipgloss.Color("#f96870")
	white  = lipgloss.Color("#CDD6F4")
	black  = lipgloss.Color("#080808")
	grey   = lipgloss.Color("#454759")

	peach    = lipgloss.Color("#fab387")
	blue     = lipgloss.Color("#89B4FA")
	pink     = lipgloss.Color("#f38ba8")
	purple   = lipgloss.Color("#cba6f8")
	flamingo = lipgloss.Color("#f2cdcd")
	teal     = lipgloss.Color("#94e2d5")
	lavender = lipgloss.Color("#b4befe")
)

func Color(text string, color color.Color) string {
	return lipgloss.NewStyle().Foreground(color).Render(text)
}

func Colorf(text string, color color.Color, args ...any) string {
	return Color(fmt.Sprintf(text, args...), color)
}

func Success(text string) string {
	return Green(text)
}

func Successf(text string, args ...any) string {
	return fmt.Sprintf(Success(text), args...)
}

func Warn(text string) string {
	return Yellow(text)
}

func Warnf(text string, args ...any) string {
	return fmt.Sprintf(Warn(text), args...)
}

func Danger(text string) string {
	return Red(text)
}

func Dangerf(text string, args ...any) string {
	return fmt.Sprintf(Danger(text), args...)
}

func Green(text string) string {
	return Color(text, green)
}

func Greenf(text string, args ...any) string {
	return fmt.Sprintf(Green(text), args...)
}

func Yellow(text string) string {
	return Color(text, yellow)
}

func Yellowf(text string, args ...any) string {
	return fmt.Sprintf(Yellow(text), args...)
}

func Red(text string) string {
	return Color(text, red)
}

func Redf(text string, args ...any) string {
	return fmt.Sprintf(Red(text), args...)
}

func White(text string) string {
	return Color(text, white)
}

func Whitef(text string, args ...any) string {
	return fmt.Sprintf(White(text), args...)
}

func Black(text string) string {
	return Color(text, black)
}

func Blackf(text string, args ...any) string {
	return fmt.Sprintf(Black(text), args...)
}

func Grey(text string) string {
	return Color(text, grey)
}

func Greyf(text string, args ...any) string {
	return fmt.Sprintf(Grey(text), args...)
}

func Peach(text string) string {
	return Color(text, peach)
}

func Peachf(text string, args ...any) string {
	return fmt.Sprintf(Peach(text), args...)
}

func Blue(text string) string {
	return Color(text, blue)
}

func Bluef(text string, args ...any) string {
	return fmt.Sprintf(Blue(text), args...)
}

func Pink(text string) string {
	return Color(text, pink)
}

func Pinkf(text string, args ...any) string {
	return fmt.Sprintf(Pink(text), args...)
}

func Purple(text string) string {
	return Color(text, purple)
}

func Purplef(text string, args ...any) string {
	return fmt.Sprintf(Purple(text), args...)
}

func Flamingo(text string) string {
	return Color(text, flamingo)
}

func Flamingof(text string, args ...any) string {
	return fmt.Sprintf(Flamingo(text), args...)
}

func Teal(text string) string {
	return Color(text, teal)
}

func Tealf(text string, args ...any) string {
	return fmt.Sprintf(Teal(text), args...)
}

func Lavender(text string) string {
	return Color(text, lavender)
}

func Lavenderf(text string, args ...any) string {
	return fmt.Sprintf(Lavender(text), args...)
}
