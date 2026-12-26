package app

import (
	"time"

	"github.com/lewenbraun/vobject/internal/datetime"
	"github.com/lewenbraun/vobject/internal/recur"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	expandArguments   = "Expand needs an input file, a start and an end date"
	unknownTimezone   = "Unknown timezone: "
	incorrectBoundary = "The supplied iCalendar datetime value is incorrect: "
)

type expandWindow struct {
	start, end time.Time
	timeZone   *time.Location
}

func (c *CLI) setTimezone(value optionValue) error {
	location, err := time.LoadLocation(value.text)
	if value.isFlag || err != nil {
		return &usageError{message: unknownTimezone + value.String()}
	}

	c.timeZone = location

	return nil
}

func (c *CLI) expandWindow() (expandWindow, error) {
	start, err := parseBoundary(c.windowStart)
	if err != nil {
		return expandWindow{}, err
	}

	end, err := parseBoundary(c.windowEnd)
	if err != nil {
		return expandWindow{}, err
	}

	timeZone := c.timeZone
	if timeZone == nil {
		timeZone = time.UTC
	}

	return expandWindow{start: start, end: end, timeZone: timeZone}, nil
}

func parseBoundary(text string) (time.Time, error) {
	moment, interval, err := datetime.Parse(text, time.UTC)
	if err != nil {
		return time.Time{}, err
	}

	if interval != nil {
		return time.Time{}, vobject.NewInvalidDataError(incorrectBoundary + text)
	}

	return moment, nil
}

func (c *CLI) prepareWindow(command string) error {
	if !windowCommands[command] {
		return nil
	}

	window, err := c.expandWindow()
	c.window = window

	return err
}

func expandCommand(cli *CLI, document *vobject.Document) (int, error) {
	expanded, err := recur.Expand(document, cli.window.start, cli.window.end, cli.window.timeZone)
	if err != nil {
		return exitOK, err
	}

	cli.write(expanded.Serialize())

	return exitOK, nil
}
