package app

type color string

const (
	colorCyan    color = "cyan"
	colorRed     color = "red"
	colorYellow  color = "yellow"
	colorBlue    color = "blue"
	colorGreen   color = "green"
	colorDefault color = "default"
	colorPurple  color = "purple"
)

var ansiCodes = map[color]string{
	colorCyan:    "1;36",
	colorRed:     "1;31",
	colorYellow:  "1;33",
	colorBlue:    "0;34",
	colorGreen:   "0;32",
	colorDefault: "0",
	colorPurple:  "0;35",
}

func colorize(tint color, text string) string {
	return colorizeResetTo(tint, text, colorDefault)
}

func colorizeResetTo(tint color, text string, resetTo color) string {
	return "\033[" + ansiCodes[tint] + "m" + text + "\033[" + ansiCodes[resetTo] + "m"
}
