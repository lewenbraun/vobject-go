package app

const (
	itipCommandName        = "itip"
	itipProcessCommandName = "itip-process"
	freebusyCommandName    = "freebusy"
	noneArgument           = "none"
	itipArguments          = "Itip needs an old and a new calendar (use none for a missing one)"
	itipProcessArguments   = "Itip-process needs a message and an optional existing calendar"
	freebusyArguments      = "Freebusy needs a calendar file, a start and an end date"
	userRequired           = "The --user option is required for itip"
	inputPosition          = 1
	outputPosition         = 2
	startPosition          = 2
	endPosition            = 3
)

type commandShape struct {
	minimum int
	maximum int
	missing string
}

var defaultShape = commandShape{minimum: 1, maximum: 2, missing: inputRequired}

var commandShapes = map[string]commandShape{
	expandCommandName:      {minimum: 3, maximum: 3, missing: expandArguments},
	freebusyCommandName:    {minimum: 3, maximum: 3, missing: freebusyArguments},
	itipCommandName:        {minimum: 2, maximum: 2, missing: itipArguments},
	itipProcessCommandName: {minimum: 1, maximum: 2, missing: itipProcessArguments},
}

var windowCommands = map[string]bool{expandCommandName: true, freebusyCommandName: true}

func shapeOf(command string) commandShape {
	if shape, known := commandShapes[command]; known {
		return shape
	}

	return defaultShape
}

func (c *CLI) readPositional(positional []string) (string, int, error) {
	switch {
	case len(positional) == 0:
		c.showHelp()

		return "", exitUsage, nil
	case len(positional) == 1:
		return "", exitOK, &usageError{message: inputRequired}
	}

	command := positional[0]
	shape := shapeOf(command)
	arguments := len(positional) - 1
	switch {
	case arguments > shape.maximum:
		return "", exitOK, &usageError{message: tooManyArguments}
	case !isKnownCommand(command):
		return "", exitOK, &usageError{message: unknownCommand + command}
	case arguments < shape.minimum:
		return "", exitOK, &usageError{message: shape.missing}
	}

	return command, exitOK, c.assignPositional(positional)
}

func isKnownCommand(command string) bool {
	_, known := commands[command]

	return known
}

func (c *CLI) assignPositional(positional []string) error {
	c.outputPath = stdioPath
	switch positional[0] {
	case expandCommandName, freebusyCommandName:
		c.inputPath = positional[inputPosition]
		c.windowStart, c.windowEnd = positional[startPosition], positional[endPosition]
	case itipCommandName:
		c.oldPath, c.newPath = positional[inputPosition], positional[outputPosition]
		if c.userHref == "" {
			return &usageError{message: userRequired}
		}
	case itipProcessCommandName:
		c.messagePath, c.existingPath = positional[inputPosition], noneArgument
		if len(positional) > outputPosition {
			c.existingPath = positional[outputPosition]
		}
	default:
		c.inputPath = positional[inputPosition]
		if len(positional) > outputPosition {
			c.outputPath = positional[outputPosition]
		}
	}

	return nil
}
